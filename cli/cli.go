// Package cli is the Vale command line.
//
// The vale binary is a thin wrapper around Run. Other programs can call Run to
// offer the same command line, in process, without exiting.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/matthewbaggett/vale/v3/internal/core"
	"github.com/matthewbaggett/vale/v3/internal/lint"
	"github.com/matthewbaggett/vale/v3/internal/pkgsync"
	"github.com/matthewbaggett/vale/v3/internal/system"
)

// Version is the version `--version` reports. The vale binary sets it from its
// own release variable; a program that embeds the command line can set it too.
var Version = "master"

// Run runs the Vale command line and returns its exit code.
//
// args are the command-line arguments without the program name, as in
// os.Args[1:]. Input comes from stdin, output goes to stdout and diagnostics
// to stderr. Run never exits the process, and no state is kept between calls,
// so it may be called more than once.
//
// Version and the color setting of pterm are process-wide: Run sets the second
// back as it found it before it returns.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if stdin == nil {
		stdin = eofReader{}
	}

	exe, err := os.Executable()
	if err != nil {
		exe = "vale"
	}

	return run(&env{stdin: stdin, stdout: stdout, stderr: stderr, exe: exe}, args)
}

type eofReader struct{}

func (eofReader) Read([]byte) (int, error) { return 0, io.EOF }

func looksLikeStdin(s string) int {
	isDir := system.IsDir(s)
	if !(system.FileExists(s) || isDir) && s != "" {
		return 1
	} else if isDir {
		return 0
	}
	return -1
}

func doLint(e *env, args []string, l *lint.Linter, glob string) ([]*core.File, error) {
	var linted []*core.File
	var err error

	length := len(args)
	if length == 1 && looksLikeStdin(args[0]) == 1 { //nolint:gocritic
		// Case 1:
		//
		// $ vale "some text in a string"
		linted, err = l.LintString(args[0])
	} else if length > 0 {
		// Case 2:
		//
		// $ vale file1 dir1 file2
		input := []string{}
		for _, file := range args {
			status := looksLikeStdin(file)
			if status == 1 {
				return linted, core.NewE100(
					"input",
					fmt.Errorf("argument '%s' does not exist", file),
				)
			}
			input = append(input, file)
		}
		linted, err = l.Lint(input, glob)
	} else {
		// Case 3:
		//
		// $ cat file.md | vale
		stdin, readErr := io.ReadAll(e.stdin)
		if readErr != nil {
			return linted, core.NewE100("stdin", readErr)
		}
		linted, err = l.LintString(string(stdin))
		if err != nil {
			return linted, core.NewE100("stdin", err)
		}
	}

	return linted, err
}

// handleError reports err and returns the exit code of a failed run.
func handleError(e *env, err error, output string) int {
	ShowError(err, output, e.stderr)
	return 2
}

func run(e *env, osArgs []string) int {
	pkgsync.Version = Version

	defer setColor(e.stdout)()

	var flags core.CLIFlags
	fs := newFlagSet(&flags, e.stderr)

	stopProfiling := startProfiling(e.stderr)
	defer stopProfiling()

	if err := fs.Parse(osArgs); err != nil {
		fmt.Fprintln(e.stderr, err)
		PrintUsage(e.stderr, fs)
		return 2
	}
	configureColor(flags.NoColor)

	args := fs.Args()
	argc := len(args)

	if flags.Version {
		fmt.Fprintln(e.stdout, "vale version "+Version)
		return 0
	} else if argc == 0 && !flags.Help && !e.isPiped() {
		PrintIntro(e.stdout)
		return 0
	}

	// `vale help`, `vale help <command>`.
	if argc > 0 && args[0] == "help" {
		if argc > 1 {
			if cmd, ok := commands[args[1]]; ok && !cmd.Hidden {
				PrintCommandUsage(e.stdout, args[1], cmd)
				return 0
			}
		}
		PrintUsage(e.stdout, fs)
		return 0
	}

	if argc > 0 {
		cmd, exists := commands[args[0]]

		// A bare word that is nearly a command is a typo, not a document.
		// Linting it as one reported "0 errors ... in stdin" and exited 0,
		// which reads as a clean run of something that never ran.
		if !exists && argc == 1 {
			if suggestion, ok := didYouMean(args[0]); ok {
				reportUnknownCommand(e.stderr, args[0], suggestion)
				return 2
			}
		}

		if exists {
			// `vale sync --help` is a question about sync, not about Vale.
			if flags.Help {
				PrintCommandUsage(e.stdout, args[0], cmd)
				return 0
			}

			err := cmd.Run(e, args[1:], &flags)
			stopProfiling()

			// Failing test cases mean Vale worked and the configuration did
			// not, which is the same distinction `vale file.md` draws between
			// exiting 1 and exiting 2. The command has already reported them.
			if errors.Is(err, errTestFailed) {
				return 1
			} else if err != nil {
				return handleError(e, err, flags.Output)
			}

			return 0
		}
	}

	// Help asked for without a command is a question about Vale.
	if flags.Help {
		PrintUsage(e.stdout, fs)
		return 0
	}

	config, err := core.ReadPipeline(&flags, false)
	if err != nil {
		return handleError(e, err, flags.Output)
	}

	linter, err := lint.NewLinter(config)
	if err != nil {
		return handleError(e, err, flags.Output)
	}

	// Documents that couldn't be linted are reported after the alerts of the
	// rest, and the run exits as an error.
	linted, err := doLint(e, args, linter, flags.Glob)
	var docErrs lint.DocumentErrors
	if err != nil && !errors.As(err, &docErrs) {
		return handleError(e, err, flags.Output)
	}

	exit := func(hasErrors bool) int {
		for _, de := range docErrs {
			ShowError(de, flags.Output, e.stderr)
		}
		switch {
		case len(docErrs) > 0:
			return 2
		case hasErrors && !flags.NoExit:
			return 1
		}
		return 0
	}

	if config.Flags.Counts && config.Flags.Output == "JSON" {
		return exit(PrintJSONAlertsWithCounts(e.stdout, linted, countAlerts(linter.Manager, linted)))
	}

	hasErrors, err := PrintAlerts(e, linted, config)
	if err != nil {
		return handleError(e, err, flags.Output)
	}
	return exit(hasErrors)
}

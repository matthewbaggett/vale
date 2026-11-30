package cli

import (
	"io"

	"github.com/spf13/pflag"

	"github.com/matthewbaggett/vale/v3/internal/core"
)

// Flags are the user-defined CLI flags.
var shortcodes = map[string]string{
	"version": "v",
	"help":    "h",
}

// newFlagSet declares the flags of one run, bound to flags.
//
// ContinueOnError hands a parse error back rather than printing it and
// exiting, so the caller owns both the message and the exit code.
func newFlagSet(flags *core.CLIFlags, stderr io.Writer) *pflag.FlagSet {
	fs := pflag.NewFlagSet("vale", pflag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { PrintUsage(stderr, fs) }

	// Usage text is plain. These are built as the flags are registered, which
	// is before Vale knows where its output is going, so anything styled here
	// would still be styled when the help is piped into a file.
	fs.StringVar(&flags.Sources, "sources", "", "A list of config files to load.")
	fs.StringVar(&flags.Filter, "filter", "", "An expression to filter rules by.")
	fs.StringVar(&flags.Glob, "glob", "*", `A glob pattern (--glob='*.{md,txt}').`)
	fs.StringVar(&flags.Path, "config", "", `A file path (--config='some/file/path/.vale.ini').`)
	fs.StringVar(&flags.Output, "output", "CLI", `An output style ("line", "JSON", or a template file).`)
	fs.StringVar(&flags.InExt, "ext", ".txt", `An extension to associate with stdin (--ext=.md).`)
	fs.StringVar(&flags.InPath, "path", "", `A file path to associate with stdin (--path=docs/example.md).`)

	fs.StringVar(&flags.AlertLevel, "minAlertLevel", "",
		`The minimum level to display (--minAlertLevel=error).`)

	fs.BoolVar(&flags.NoColor, "no-color", false, "Don't colorize CLI output.")
	fs.BoolVar(&flags.PlainProgress, "plain-progress", false,
		"Log each step instead of drawing a progress bar.")
	fs.BoolVar(&flags.Wrap, "no-wrap", false, "Don't wrap CLI output.")
	fs.BoolVar(&flags.NoExit, "no-exit", false, "Don't return a nonzero exit code on errors.")
	fs.BoolVar(&flags.Counts, "counts", false,
		"Include per-check alert counts, zeros included, in JSON output.")
	fs.BoolVar(&flags.Apply, "apply", false,
		"With `vale fix`: write every unambiguous fix back to disk.")
	fs.BoolVar(&flags.Coverage, "coverage", false,
		"With `vale test`: fail when a rule produced no alert in any case.")
	fs.BoolVar(&flags.Simple, "ignore-syntax", false, "Lint all files line-by-line.")
	fs.BoolVarP(&flags.Version, "version", "v", false, "Print the current version.")
	fs.BoolVarP(&flags.Help, "help", "h", false, "Print this help message.")

	fs.BoolVar(&flags.Local, "mode-compat", false, "Prioritize local Vale configurations.")
	fs.BoolVar(&flags.Sorted, "sort", false, "Sort files by their name in output.")
	fs.BoolVar(&flags.Normalize, "normalize", false, "Replace each path separator with a slash ('/').")
	fs.BoolVar(&flags.Relative, "relative", false, "Return relative paths.")
	fs.BoolVar(&flags.IgnoreGlobal, "no-global", false, "Don't load the global configuration.")

	fs.BoolVar(&flags.Remote, "mode-rev-compat", false,
		"Prioritize remote Vale configurations.")
	fs.StringVar(&flags.Built, "built", "", "A post-processed file path.")

	return fs
}

package cli

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/pterm/pterm"
)

// isTTY reports whether f is an interactive terminal.
func isTTY(f *os.File) bool {
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// isTerminal reports whether w is an interactive terminal. A writer that is
// not a file is not.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && isTTY(f)
}

// setColor turns styling off when nobody is there to read it, and returns a
// function that puts pterm back as it was.
//
// Color is for a person looking at a terminal. Redirected to a file or piped
// into another program it is noise the reader has to strip. This runs before
// the flags are parsed so that a usage message printed during parsing is
// already plain.
//
// `NO_COLOR` is honored a layer down, by pterm.
func setColor(stdout io.Writer) (restore func()) {
	prev := pterm.PrintColor
	if !isTerminal(stdout) {
		pterm.DisableColor()
	}
	return func() { pterm.PrintColor = prev }
}

// configureColor applies the flags, once they are known.
func configureColor(noColor bool) {
	if noColor {
		pterm.DisableColor()
	}
}

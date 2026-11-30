package cli

import (
	"io"
	"os"
)

// env is what one run of the command line reads from and writes to.
//
// Everything a run needs from the process is held here, so that two runs in
// one process never share a stream or a flag.
type env struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer

	// exe is the path of the running program, which `--relative` measures
	// paths against.
	exe string
}

// isPiped reports whether input is being fed to stdin rather than typed into
// a terminal. A reader that is not a file is always input that was handed in.
func (e *env) isPiped() bool {
	f, ok := e.stdin.(*os.File)
	if !ok {
		return true
	}
	stat, err := f.Stat()
	if err != nil || (stat.Mode()&os.ModeCharDevice) != 0 {
		return false
	}
	return true
}

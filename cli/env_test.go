package cli

import (
	"bytes"
	"io"
	"strings"
)

// testEnv is an env that discards its output and has no input.
func testEnv() *env {
	return &env{
		stdin:  strings.NewReader(""),
		stdout: io.Discard,
		stderr: &bytes.Buffer{},
		exe:    "vale",
	}
}

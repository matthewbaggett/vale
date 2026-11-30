package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/matthewbaggett/vale/v3/internal/core"
	"github.com/matthewbaggett/vale/v3/internal/pkgsync"
	"github.com/matthewbaggett/vale/v3/internal/system"
)

func init() {
	commands["install"] = command{
		Run:     install,
		Summary: "Install a package from a URL.",
		Hidden:  true,
	}
}

func install(e *env, args []string, flags *core.CLIFlags) error {
	cfg, err := core.ReadPipeline(flags, false)
	if err != nil {
		return err
	}

	style := filepath.Join(cfg.StylesPath(), args[0])
	if system.IsDir(style) {
		os.RemoveAll(style) // Remove existing version
	}

	err = pkgsync.Fetch(args[1], cfg.StylesPath())
	if err != nil {
		return sendResponse(e.stdout,
			fmt.Sprintf("Failed to install '%s'", args[1]),
			err)
	}

	return sendResponse(e.stdout, fmt.Sprintf(
		"Successfully installed '%s'", args[1]), nil)
}

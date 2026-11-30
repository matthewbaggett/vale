package main

import (
	"os"

	"github.com/matthewbaggett/vale/v3/cli"
)

// version is set during the release build process.
var version = "master"

func init() { cli.Version = version }

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

package cli

import (
	"sort"

	"github.com/matthewbaggett/vale/v3/internal/core"
)

// PrintAlerts prints the given alerts in the user-specified format.
func PrintAlerts(e *env, linted []*core.File, config *core.Config) (bool, error) {
	if config.Flags.Sorted {
		sort.Sort(core.ByName(linted))
	}
	switch config.Flags.Output {
	case "JSON":
		return PrintJSONAlerts(e.stdout, linted), nil
	case "line":
		return PrintLineAlerts(e.stdout, e.exe, linted, config.Flags.Relative), nil
	case "CLI":
		return PrintVerboseAlerts(e.stdout, linted, config.Flags.Wrap), nil
	default:
		return PrintCustomAlerts(e.stdout, linted, config)
	}
}

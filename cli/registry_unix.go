//go:build !windows
// +build !windows

package cli

func unsetManifestRegistry(_ string) error {
	return nil
}

func setManifestRegistry(_, _ string) error {
	return nil
}

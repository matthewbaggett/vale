package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type runResult struct {
	code   int
	stdout string
	stderr string
}

func runCLI(t *testing.T, stdin string, args ...string) runResult {
	t.Helper()

	var stdout, stderr bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &stdout, &stderr)
	return runResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func runFixture(t *testing.T) (root, cfg string) {
	t.Helper()

	root = t.TempDir()
	files := map[string]string{
		".vale.ini": "StylesPath = styles\nMinAlertLevel = suggestion\n\n[*]\nBasedOnStyles = T\n",
		"styles/T/Swap.yml": "extends: substitution\nmessage: \"Use '%s'.\"\nlevel: error\n" +
			"swap:\n  utilize: use\n",
		"dirty.md": "We utilize the cache.\n",
		"clean.md": "We use the cache.\n",
	}
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root, filepath.Join(root, ".vale.ini")
}

// TestRunTwice calls Run repeatedly in one process, with different arguments,
// and checks that each call has its own streams, flags and exit code.
func TestRunTwice(t *testing.T) {
	root, cfg := runFixture(t)
	dirty := filepath.Join(root, "dirty.md")
	clean := filepath.Join(root, "clean.md")

	// A flag set on one run does not leak into the next.
	first := runCLI(t, "", "--config", cfg, "--output=JSON", dirty)
	if first.code != 1 {
		t.Fatalf("first exit = %d, want 1; stderr: %s", first.code, first.stderr)
	}
	var alerts map[string][]map[string]any
	if err := json.Unmarshal([]byte(first.stdout), &alerts); err != nil {
		t.Fatalf("first stdout is not JSON: %v\n%s", err, first.stdout)
	}
	if len(alerts[dirty]) != 1 || first.stderr != "" {
		t.Errorf("first: alerts = %v, stderr = %q", alerts, first.stderr)
	}

	second := runCLI(t, "", "--config", cfg, clean)
	if second.code != 0 {
		t.Fatalf("second exit = %d, want 0; stderr: %s", second.code, second.stderr)
	}
	if strings.Contains(second.stdout, "{") || !strings.Contains(second.stdout, "0 errors") {
		t.Errorf("second stdout carries the first run's output style: %q", second.stdout)
	}
	if second.stderr != "" {
		t.Errorf("second stderr = %q", second.stderr)
	}
}

func TestRunStdin(t *testing.T) {
	_, cfg := runFixture(t)

	got := runCLI(t, "We utilize the cache.\n", "--config", cfg, "--output=line", "--ext=.md")
	if got.code != 1 {
		t.Fatalf("exit = %d, want 1; stderr: %s", got.code, got.stderr)
	}
	if !strings.Contains(got.stdout, "T.Swap") || !strings.Contains(got.stdout, "stdin") {
		t.Errorf("stdout = %q", got.stdout)
	}

	got = runCLI(t, "We use the cache.\n", "--config", cfg, "--output=line", "--ext=.md")
	if got.code != 0 || got.stdout != "" || got.stderr != "" {
		t.Errorf("clean stdin: %+v", got)
	}
}

func TestRunFileArgument(t *testing.T) {
	root, cfg := runFixture(t)

	got := runCLI(t, "", "--config", cfg, "--output=line", filepath.Join(root, "dirty.md"))
	if got.code != 1 || !strings.Contains(got.stdout, "dirty.md:1:") {
		t.Errorf("dirty file: %+v", got)
	}

	got = runCLI(t, "", "--config", cfg, "--output=line", filepath.Join(root, "clean.md"))
	if got.code != 0 || got.stdout != "" {
		t.Errorf("clean file: %+v", got)
	}
}

func TestRunMissingConfig(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.ini")

	got := runCLI(t, "", "--config", missing, "x.md")
	if got.code != 2 || got.stdout != "" || got.stderr == "" {
		t.Errorf("missing config: %+v", got)
	}
}

func TestRunVersion(t *testing.T) {
	old := Version
	Version = "v9.9.9"
	t.Cleanup(func() { Version = old })

	got := runCLI(t, "", "--version")
	if got.code != 0 || got.stdout != "vale version v9.9.9\n" || got.stderr != "" {
		t.Errorf("--version: %+v", got)
	}
}

func TestRunHelp(t *testing.T) {
	got := runCLI(t, "", "--help")
	if got.code != 0 || got.stderr != "" {
		t.Fatalf("--help: code %d, stderr %q", got.code, got.stderr)
	}
	for _, want := range []string{"vale - A command-line linter", "--config", "Commands:"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("--help stdout lacks %q", want)
		}
	}
}

func TestRunMissingFile(t *testing.T) {
	_, cfg := runFixture(t)
	missing := filepath.Join(t.TempDir(), "gone.md")

	got := runCLI(t, "", "--config", cfg, missing, "also-gone.md")
	if got.code != 2 || got.stdout != "" || !strings.Contains(got.stderr, "does not exist") {
		t.Errorf("missing file: %+v", got)
	}
}

func TestRunBadFlag(t *testing.T) {
	got := runCLI(t, "", "--bogus")
	if got.code != 2 || got.stdout != "" || !strings.Contains(got.stderr, "bogus") {
		t.Errorf("bad flag: code %d, stdout %q", got.code, got.stdout)
	}
}

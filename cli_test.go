package main_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/cmd"
)

// TestCLIUniqueAliases verifies that no two subcommands share a command name or alias.
func TestCLIUniqueAliases(t *testing.T) {
	t.Parallel()
	seen := make(map[string]string)
	for _, c := range cmd.Cmd.Commands() {
		if c.Hidden {
			continue
		}
		names := append([]string{c.Name()}, c.Aliases...)
		for _, name := range names {
			if prev, exists := seen[name]; exists {
				t.Errorf("command name/alias %q is registered by both %q and %q", name, prev, c.Name())
			}
			seen[name] = c.Name()
		}
	}
}

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "retrotxt")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	c := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("failed to build retrotxt binary: %v\n%s", err, out)
	}
	return bin
}

func runCLI(t *testing.T, bin string, stdin string, args ...string) (string, string, error) {
	t.Helper()
	c := exec.CommandContext(t.Context(), bin, args...)
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	if stdin != "" {
		c.Stdin = strings.NewReader(stdin)
	}
	err := c.Run()
	return stdout.String(), stderr.String(), err
}

func TestCLISmoke(t *testing.T) {
	t.Parallel()
	bin := buildCLI(t)

	const (
		asciiFile = "sample/plaintext/us-ascii.txt"
		utf8File  = "sample/plaintext/utf-8.txt"
	)

	tests := []struct {
		name       string
		args       []string
		stdin      string
		wantErr    bool
		wantStdout string
		wantStderr string
	}{
		// Root & metadata
		{name: "root help", args: []string{"--help"}, wantStdout: "Retrotxt"},
		{name: "root version", args: []string{"--version"}, wantStdout: "retrotxt"},
		{name: "root no args", args: nil, wantStdout: "Usage:"},
		{name: "unknown command", args: []string{"nonexistent-subcommand"}, wantErr: true},

		// view & shortcut
		{name: "view file", args: []string{"view", asciiFile}, wantStdout: "ASCII"},
		{name: "view shortcut", args: []string{asciiFile}, wantStdout: "ASCII"},
		{name: "view multi file", args: []string{"view", asciiFile, utf8File}, wantStdout: "UTF-8"},
		{name: "view pipe", args: []string{"view"}, stdin: "hello retrotxt\n", wantStdout: "hello retrotxt"},
		{
			name:       "view pipe ignores filenames",
			args:       []string{"view", asciiFile},
			stdin:      "hello retrotxt\n",
			wantStdout: "hello retrotxt", wantStderr: "ignoring [filenames]",
		},
		{name: "view no args", args: []string{"view"}, wantStdout: "Usage:"},
		{name: "view missing file", args: []string{"view", "does-not-exist.txt"}, wantErr: true},

		// dump
		{name: "dump file", args: []string{"dump", asciiFile}, wantStdout: "00000000"},
		{name: "dump glob", args: []string{"dump", "sample/plaintext/us-*.txt"}, wantStdout: "00000000"},
		{name: "dump pipe", args: []string{"dump"}, stdin: "hello", wantStdout: "68 65 6c 6c 6f"},
		{name: "dump no args", args: []string{"dump"}, wantStdout: "Usage:"},
		{name: "dump missing file", args: []string{"dump", "does-not-exist.txt"}, wantErr: true},

		// info
		{name: "info file", args: []string{"info", asciiFile}, wantStdout: "us-ascii.txt"},
		{name: "info glob", args: []string{"info", "sample/plaintext/us-*.txt"}, wantStdout: "us-ascii.txt"},
		{name: "info json", args: []string{"info", "--format", "json", asciiFile}, wantStdout: `"us-ascii.txt"`},
		{name: "info pipe", args: []string{"info"}, stdin: "hello retrotxt\n", wantStdout: "plain text"},
		{name: "info no args", args: []string{"info"}, wantStdout: "Usage:"},
		{name: "info missing file", args: []string{"info", "does-not-exist.txt"}, wantErr: true},

		// codepage & sample commands
		{name: "list", args: []string{"list"}, wantStdout: "IBM Code Page 437"},
		{name: "lang", args: []string{"lang"}, wantStdout: "English"},
		{name: "table cp437", args: []string{"table", "cp437"}, wantStdout: "IBM Code Page 437"},
		{name: "table all", args: []string{"table", "--all"}, wantStdout: "IBM Code Page 437"},
		{name: "tables", args: []string{"tables"}, wantStdout: "IBM Code Page 437"},
		{name: "example", args: []string{"example"}, wantStdout: "ANSI art"},
		{name: "example view", args: []string{"example", "us-ascii"}, wantStdout: "ASCII"},

		// hex & dec
		{name: "hex", args: []string{"hex", "FF"}, wantStdout: "255"},
		{name: "hex raw", args: []string{"hex", "--raw", "FF"}, wantStdout: "255"},
		{name: "dec", args: []string{"dec", "255"}, wantStdout: "FF"},
		{name: "dec raw", args: []string{"dec", "--raw", "255"}, wantStdout: "FF"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, err := runCLI(t, bin, tc.stdin, tc.args...)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (stdout=%q, stderr=%q)", stdout, stderr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
			}
			if tc.wantStdout != "" && !strings.Contains(stdout, tc.wantStdout) {
				t.Errorf("stdout did not contain %q\nstdout: %s\nstderr: %s", tc.wantStdout, stdout, stderr)
			}
			if tc.wantStderr != "" && !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr did not contain %q\nstdout: %s\nstderr: %s", tc.wantStderr, stdout, stderr)
			}
		})
	}
}

// TestCLIMultiFileSeparator verifies that view and dump print a separator between
// multiple files even when filenames are 1 character long.
func TestCLIMultiFileSeparator(t *testing.T) {
	t.Parallel()
	bin := buildCLI(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("first\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b"), []byte("second\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, sub := range []string{"view", "dump"} {
		t.Run(sub, func(t *testing.T) {
			t.Parallel()
			c := exec.CommandContext(t.Context(), bin, sub, "a", "b")
			c.Dir = dir
			var stdout, stderr bytes.Buffer
			c.Stdout = &stdout
			c.Stderr = &stderr
			if err := c.Run(); err != nil {
				t.Fatalf("unexpected error: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
			}
			if !strings.Contains(stdout.String(), "────") {
				t.Errorf("%s did not print a separator between 1-char files\nstdout:\n%s", sub, stdout.String())
			}
		})
	}
}

// TestCLIShortcutRespectsAliases verifies that viewCmdShortcut does not hijack
// a subcommand alias when a file with the same name exists in the working directory.
func TestCLIShortcutRespectsAliases(t *testing.T) {
	t.Parallel()
	bin := buildCLI(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "l"), []byte("dummy file content\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := exec.CommandContext(t.Context(), bin, "l")
	c.Dir = dir
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		t.Fatalf("unexpected error: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "IBM Code Page 437") {
		t.Errorf("expected alias 'l' to run 'list', got:\n%s", stdout.String())
	}
}

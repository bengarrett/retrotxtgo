package version_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/cmd/version"
	"github.com/bengarrett/retrotxtgo/meta"
	"github.com/gookit/color"
	"github.com/nalgeon/be"
)

func TestTemplate(t *testing.T) { //nolint:paralleltest
	origVersion := meta.App.Version
	origColor := color.Enable
	t.Cleanup(func() {
		meta.App.Version = origVersion
		color.Enable = origColor
	})
	meta.App.Version = meta.GoBuild
	color.Enable = false

	tests := []struct {
		name string
		want string
	}{
		{"©", "©"},
		{"© date", meta.Copyright},
		{"path", "path:"},
	}
	s := strings.Builder{}
	if err := version.Template(t.Context(), &s); err != nil {
		t.Fatalf("Template() error = %v", err)
	}
	for _, tt := range tests {
		if !strings.Contains(s.String(), tt.want) {
			t.Errorf("Template() does not contain %q\n%s", tt.want, s.String())
		}
	}
}

func TestTerminal(t *testing.T) {
	t.Parallel()
	s := version.Terminal()
	want := "unknown"
	if runtime.GOOS == "windows" {
		want = "PowerShell"
	}
	be.True(t, strings.Contains(s, want))
}

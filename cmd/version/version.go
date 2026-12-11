// Package version provides the stdout template for the version flag.
package version

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/bengarrett/retrotxtgo/cmd/update"
	"github.com/bengarrett/retrotxtgo/meta"
	"github.com/charmbracelet/lipgloss"
	"github.com/gookit/color"
	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// Template writes the application version, copyright and build variables.
func Template(ctx context.Context, wr io.Writer) error {
	const format = "cmd version template: %w"
	if wr == nil {
		wr = io.Discard
	}
	const c = "\u00A9"
	exe, err := Self()
	if err != nil {
		exe = err.Error()
	}
	// Update check is best-effort; offline or API errors must not break --version.
	tag, _ := update.Check(ctx)
	appDate := ""
	if meta.App.Date != meta.Placeholder {
		appDate = fmt.Sprintf(" (%s)", meta.App.Date)
	}

	// Define lipgloss styles
	borderStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1)

	treeStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("244"))

	// Build the version information
	content := fmt.Sprintf("%s %s\n", meta.Name, meta.String())
	content += fmt.Sprintf("%s %s Ben Garrett\n", meta.Copyright, c)
	content += color.Primary.Sprint(meta.URL) + "\n\n"

	// Create a tree structure for system info
	content += treeStyle.Render("┌ build: ") + fmt.Sprintf("%s %s%s\n", runtime.Compiler, meta.App.BuiltBy, appDate)
	content += treeStyle.Render("├ platform: ") + fmt.Sprintf("%s/%s\n", runtime.GOOS, runtime.GOARCH)
	content += treeStyle.Render("├ terminal: ") + Terminal() + "\n"
	content += treeStyle.Render("├ go: ") + strings.Replace(runtime.Version(), "go", "v", 1) + "\n"
	content += treeStyle.Render("└ path: ") + exe + "\n"

	if tag != "" {
		content += "\n"
		content += update.NoticeString(meta.App.Version, tag)
		content += "\n"
	}

	// Apply border styling
	styled := borderStyle.Render(content)

	if _, err := fmt.Fprint(wr, styled); err != nil {
		return fmt.Errorf(format, err)
	}
	return nil
}

// Self returns the path to the executable (this) program.
func Self() (string, error) {
	const format = "self error: %w"
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf(format, err)
	}
	return exe, nil
}

// Terminal attempts to determine the host shell environment.
func Terminal() string {
	const win = "windows"
	unknown := func() string {
		if runtime.GOOS == win {
			return "PowerShell"
		}
		return "unknown"
	}
	fd := fd()
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return unknown()
	}
	defer restoreTerm(oldState)
	w, h, sizeErr := term.GetSize(fd)
	// code source: https://gist.github.com/mattn/00cf5b7e38f4cceaf7077f527479870c
	if os.Getenv("WT_SESSION") != "" {
		return formatTermSize("Windows Terminal", w, h, sizeErr)
	}
	if isatty.IsCygwinTerminal(os.Stdout.Fd()) {
		return formatTermSize("Cygwin", w, h, sizeErr)
	}
	if tp := os.Getenv("TERM_PROGRAM"); tp != "" {
		return formatTermSize(tp, w, h, sizeErr)
	}
	const timeout = 50 * time.Millisecond
	if err := os.Stdin.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return unknown()
	}
	defer func() {
		_ = os.Stdin.SetReadDeadline(time.Time{})
	}()
	if _, err = os.Stdout.Write([]byte("\x1b[c")); err != nil {
		return unknown()
	}

	var b [100]byte
	n, err := os.Stdin.Read(b[:])
	if err != nil {
		return unknown()
	}
	if n > 0 {
		return formatTermSize("VT100 compatible", w, h, sizeErr)
	}
	return unknown()
}

func formatTermSize(name string, w, h int, sizeErr error) string {
	if sizeErr != nil {
		return name
	}
	return fmt.Sprintf("%s (%dx%d)", name, w, h)
}

func restoreTerm(oldState *term.State) {
	if err := term.Restore(fd(), oldState); err != nil {
		fmt.Fprintf(os.Stderr, "restore terminal: %v\n", err)
	}
}

func fd() int {
	ufd := os.Stdin.Fd()
	if ufd > math.MaxInt {
		return math.MaxInt
	}
	return int(ufd)
}

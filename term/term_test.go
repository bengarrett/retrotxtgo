package term_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/term"
	"github.com/gookit/color"
)

func init() {
	color.Enable = false
}

func ExampleAlert() {
	fmt.Print(term.Alert(), "something went wrong")
	// Output:Problem:
	// something went wrong
}

func ExampleComment() {
	fmt.Print(term.Comment("Hi"))
	// Output:Hi
}

func ExampleBool() {
	fmt.Println(term.Bool(true), "yes")
	fmt.Println(term.Bool(false), "no")
	// Output:✓ yes
	// ✗ no
}

func ExampleOptions() {
	term.Options(os.Stdout, "this is a list of options",
		false, false, "option3", "option2", "option1")
	// Output:this is a list of options.
	//   Options: option1, option2, option3
}

func ExampleBorder() {
	term.Border(os.Stdout, "hi")
	// Output: ┌────┐
	// │ hi │
	// └────┘
}

func ExampleCenter() {
	fmt.Print("[" + term.Center(10, "hi") + "]")
	// Output:[    hi]
}

func ExampleHR() {
	term.HR(os.Stdout, 8)
	// Output:────────
}

func ExampleHead() {
	term.Head(os.Stdout, 10, "heading")
	// Output:──────────
	//  heading
}

func ExampleUnderlineChar() {
	color.Enable = true
	defer func() { color.Enable = false }()
	s, _ := term.UnderlineChar("Z")
	fmt.Print(s)
	// Output:[0m[4mZ[0m
}

func TestTerm(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		wantTerm string
	}{
		{"", "terminal256"},
		{"xterm", "terminal"},
		{"xterm-color", "terminal"},
		{"xterm-mono", "none"},
		{"rxvt-unicode-256color", "terminal256"},
	}
	t.Run("", func(t *testing.T) {
		t.Parallel()
		for _, tt := range tests {
			if gotTerm := term.Term("", tt.name); gotTerm != tt.wantTerm {
				t.Errorf("Term() = %v, want %v", gotTerm, tt.wantTerm)
			}
		}
	})
}

func TestTerm16M(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		wantTerm string
	}{
		{"24bit", "terminal16m"},
		{"truecolor", "terminal16m"},
	}
	t.Run("", func(t *testing.T) {
		t.Parallel()
		for _, tt := range tests {
			if gotTerm := term.Term(tt.name, ""); gotTerm != tt.wantTerm {
				t.Errorf("Term() = %v, want %v", gotTerm, tt.wantTerm)
			}
		}
	})
}

func TestUnderlineChar(t *testing.T) { //nolint:paralleltest
	color.Enable = true
	t.Cleanup(func() { color.Enable = false })
	tests := []struct {
		name    string
		c       string
		wantS   string
		wantErr bool
	}{
		{"nil", "", "", false},
		{"ascii", "Z", "\x1b[0m\x1b[4mZ\x1b[0m", false},
		{"hex", "\x90", "", true},
		{"utf8", "\u005A", "\x1b[0m\x1b[4mZ\x1b[0m", false},
		{"░utf8", "\u2591", "\x1b[0m\x1b[4m░\x1b[0m", false},
		{"░hex", "\xe2\x96\x91", "\x1b[0m\x1b[4m░\x1b[0m", false},
		{"😀", "😀", "\x1b[0m\x1b[4m😀\x1b[0m", false},
		{"😀hex", "\xf0\x9f\x98\x80", "\x1b[0m\x1b[4m😀\x1b[0m", false},
		{"😀b", string([]byte{240, 159, 152, 128}), "\x1b[0m\x1b[4m😀\x1b[0m", false},
		{"string", "blahblah", "\x1b[0m\x1b[4mb\x1b[0m", false},
	}
	for _, tt := range tests {
		gotS, err := term.UnderlineChar(tt.c)
		if (err != nil) != tt.wantErr {
			t.Errorf("underlineChar() error = %v, wantErr %v", err, tt.wantErr)
			return
		}
		if gotS != tt.wantS {
			t.Errorf("underlineChar() = %v, want %v", gotS, tt.wantS)
		}
	}
	// color disabled returns plain first rune
	color.Enable = false
	gotS, err := term.UnderlineChar("Z")
	if err != nil || gotS != "Z" {
		t.Errorf("UnderlineChar(Z) with color disabled = (%q, %v), want (%q, nil)", gotS, err, "Z")
	}
}

func TestCenter(t *testing.T) {
	t.Parallel()
	type args struct {
		text  string
		width int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"empty", args{"", 0}, ""},
		{"even", args{"hi", 10}, "    hi"},
		{"odd", args{"hello", 10}, "  hello"},
	}
	t.Run("", func(t *testing.T) {
		t.Parallel()
		for _, tt := range tests {
			if got := term.Center(tt.args.width, tt.args.text); got != tt.want {
				t.Errorf("Center() = %q, want %q", got, tt.want)
			}
		}
	})
}

func TestBorderString(t *testing.T) {
	t.Parallel()
	got := term.BorderString("hello")
	if !strings.Contains(got, "hello") || !strings.Contains(got, "─") {
		t.Errorf("BorderString() = %q, expected bordered text", got)
	}
}

func TestGetEnv(t *testing.T) {
	const key = "RETROTXT_TEST_ENV"
	t.Setenv(key, "value123")
	if got := term.GetEnv(key); got != "value123" {
		t.Errorf("GetEnv(%q) = %q, want %q", key, got, "value123")
	}
	if got := term.GetEnv("RETROTXT_UNSET_ENV_KEY"); got != "" {
		t.Errorf("GetEnv(unset) = %q, want empty", got)
	}
}

func TestStyleHelpers(t *testing.T) {
	t.Parallel()
	if got := term.Inform(); got == "" {
		t.Errorf("Inform() returned empty string")
	}
	if got := term.Example("retrotxt list"); !strings.Contains(got, "retrotxt list") {
		t.Errorf("Example() = %q", got)
	}
	if got := term.Fuzzy("hint"); !strings.Contains(got, "hint") {
		t.Errorf("Fuzzy() = %q", got)
	}
	if got := term.Info("detail"); !strings.Contains(got, "detail") {
		t.Errorf("Info() = %q", got)
	}
	if got := term.Secondary("sub"); !strings.Contains(got, "sub") {
		t.Errorf("Secondary() = %q", got)
	}
}

func TestUnderlineKeys(t *testing.T) {
	t.Parallel()
	got := term.UnderlineKeys("color", "json.min", "text")
	if !strings.Contains(got, "color") || !strings.Contains(got, "json.min") || !strings.Contains(got, "text") {
		t.Errorf("UnderlineKeys() = %q", got)
	}
}

func TestOptionsFlags(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	term.Options(&sb, "format", true, true, "color", "json", "text")
	got := sb.String()
	if !strings.Contains(got, "format") || !strings.Contains(got, "color") || !strings.Contains(got, "json") {
		t.Errorf("Options() = %q", got)
	}
}

func TestTermBasicTypes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		basic string
		want  string
	}{
		{"linux", "none"},
		{"konsole-256color", "terminal256"},
		{"rxvt-unicode", "terminal256"},
		{"vt100", "terminal"},
		{"xterm-16color", "terminal"},
		{"xterm-88color", "terminal"},
	}
	for _, tt := range tests {
		if got := term.Term("", tt.basic); got != tt.want {
			t.Errorf("Term(\"\", %q) = %q, want %q", tt.basic, got, tt.want)
		}
	}
}

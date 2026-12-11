package logs_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/logs"
	"github.com/gookit/color"
	"github.com/nalgeon/be"
)

var ErrTest = errors.New("something went wrong")

func init() {
	color.Enable = false
}

func ExampleHint() {
	err := errors.New("oops") //nolint:goerr113
	fmt.Print(logs.Hint(err, "helpme"))
	// Output: Problem:
	// oops.
	//  run retrotxt helpme
}

func ExampleSprint() {
	err := errors.New("oops") //nolint:goerr113
	fmt.Print(logs.Sprint(err))
	// Output: Problem:
	// oops.
}

func ExampleSprintCmd() {
	err := errors.New("oops") //nolint:goerr113
	fmt.Print(logs.SprintCmd(err, "helpme"))
	// Output: Problem:
	//  the command helpme does not exist, oops
}

func ExampleSprintFlag() {
	err := errors.New("oops") //nolint:goerr113
	fmt.Print(logs.SprintFlag(err, "error", "err"))
	// Output: Problem:
	//  with the error --err flag, oops
}

func ExampleSprintS() {
	err := errors.New("oops")   //nolint:goerr113
	wrap := errors.New("uh-oh") //nolint:goerr113
	fmt.Print(logs.SprintS(err, wrap, "we have some errors"))
	// Output: Problem:
	//  oops "we have some errors": uh-oh
}

func TestHint_String(t *testing.T) {
	t.Parallel()
	err := logs.Hint(ErrTest, "hint")
	find := strings.Contains(err, "Problem:")
	be.True(t, find)
	find = strings.Contains(err, "something went wrong")
	be.True(t, find)
	err = logs.Hint(nil, "hint")
	be.True(t, err == "")
}

func TestSprint(t *testing.T) {
	t.Parallel()
	err := logs.Sprint(ErrTest)
	find := strings.Contains(err, "Problem:")
	be.True(t, find)
	find = strings.Contains(err, "something went wrong")
	be.True(t, find)
	err = logs.Sprint(nil)
	be.True(t, err == "")
}

func TestSprintCmd(t *testing.T) {
	t.Parallel()
	err1 := logs.SprintCmd(ErrTest, "hint")
	find := strings.Contains(err1, "Problem:")
	be.True(t, find)
	find = strings.Contains(err1, "something went wrong")
	be.True(t, find)
	err2 := logs.SprintCmd(nil, "hint")
	be.True(t, err2 == "")
}

func TestSprintFlag(t *testing.T) {
	t.Parallel()
	err := logs.SprintFlag(ErrTest, "hint", "dosomething")
	find := strings.Contains(err, "Problem:")
	be.True(t, find)
	find = strings.Contains(err, "with the hint --dosomething flag, something went wrong")
	be.True(t, find)
	err = logs.SprintFlag(nil, "hint", "dosomething")
	be.True(t, err == "")
}

func TestSprintS(t *testing.T) {
	t.Parallel()
	err := logs.SprintS(ErrTest, ErrTest, "hint")
	find := strings.Contains(err, "Problem:")
	be.True(t, find)
	find = strings.Contains(err, "something went wrong")
	be.True(t, find)
	err = logs.SprintS(nil, nil, "hint")
	be.True(t, err == "")
}

func TestInvalid(t *testing.T) {
	t.Parallel()
	be.Equal(t, logs.Invalid(nil, "", ""), "")
	be.Equal(t, logs.Invalid(nil, "", "", "param1"), "")

	tests := []struct {
		name  string
		err   error
		mark  string
		cmd   string
		words []string
		want  string
	}{
		{
			name:  "bad flag syntax",
			err:   errors.New("bad flag syntax: ---foo"),
			mark:  "---foo",
			cmd:   "view",
			words: []string{"bad", "flag", "syntax:", "---foo"},
			want:  "bad flag syntax",
		},
		{
			name:  "required flag",
			err:   errors.New("required flag(s) \"input\" not set"),
			mark:  "input",
			cmd:   "view",
			words: []string{"required", "flag(s)", "\"input\"", "not", "set"},
			want:  logs.ErrFlagNil.Error(),
		},
		{
			name:  "flag needs argument",
			err:   errors.New("flag needs an argument: 'i' in -i"),
			mark:  "-i",
			cmd:   "view",
			words: []string{"flag", "needs", "an", "argument:"},
			want:  logs.ErrNotNil.Error(),
		},
		{
			name:  "invalid bool argument",
			err:   errors.New("invalid argument \"foo\" for \"--help\" flag: strconv.ParseBool: parsing \"foo\""),
			mark:  "--help",
			cmd:   "retrotxt",
			words: []string{"invalid", "argument", "\"foo\"", "for", "\"--help\"", "flag:"},
			want:  logs.ErrNotBool.Error(),
		},
		{
			name:  "invalid int argument",
			err:   errors.New("invalid argument \"foo\" for \"--width\" flag: strconv.ParseInt: parsing \"foo\""),
			mark:  "--width",
			cmd:   "view",
			words: []string{"invalid", "argument", "\"foo\"", "for", "\"--width\"", "flag:"},
			want:  logs.ErrNotInt.Error(),
		},
		{
			name:  "invalid slice",
			err:   errors.New("invalid slice value"),
			mark:  "x",
			cmd:   "view",
			words: []string{"invalid", "slice", "value"},
			want:  "invalidSlice placeholder",
		},
		{
			name:  "invalid command",
			err:   errors.New("invalid command foo"),
			mark:  "view",
			cmd:   "view",
			words: []string{"invalid", "command", "foo"},
			want:  logs.ErrCmd.Error(),
		},
		{
			name:  "unmatched words",
			err:   ErrTest,
			mark:  "x",
			cmd:   "view",
			words: []string{"something", "else", "here"},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := logs.Invalid(tt.err, tt.mark, tt.cmd, tt.words...)
			if tt.want == "" {
				be.Equal(t, got, "")
				return
			}
			be.True(t, strings.Contains(got, tt.want))
		})
	}
}

func TestExecute(t *testing.T) {
	t.Parallel()

	be.Equal(t, logs.Execute(nil, true, "view"), "")

	// Fewer than 3 words returns ErrShort in test mode
	got := logs.Execute(errors.New("too short"), true, "view")
	be.True(t, strings.Contains(got, logs.ErrShort.Error()))

	// Unknown command
	got = logs.Execute(errors.New("unknown command \"foo\" for \"retrotxt\""), true, "foo")
	be.True(t, strings.Contains(got, logs.ErrCmd.Error()))
	be.True(t, strings.Contains(got, "--help"))

	// Unknown flag
	got = logs.Execute(errors.New("unknown flag: --nope"), true, "--nope")
	be.True(t, strings.Contains(got, logs.ErrFlag.Error()))

	// Unknown shorthand flag
	got = logs.Execute(errors.New("unknown shorthand flag: 'z' in -z"), true, "-z")
	be.True(t, strings.Contains(got, logs.ErrFlag.Error()))

	// Short "unknown shorthand" error must not panic on words[5]
	got = logs.Execute(errors.New("unknown shorthand flag"), true, "-z")
	be.True(t, strings.Contains(got, "unknown shorthand flag"))

	// ErrCmd
	got = logs.Execute(fmt.Errorf("%w: bad subcommand", logs.ErrCmd), true, "bad", "view")
	be.True(t, strings.Contains(got, logs.ErrCmd.Error()))
	be.True(t, strings.Contains(got, "view --help"))

	// Generic error falls back to Sprint
	got = logs.Execute(errors.New("generic three word error"), true, "view")
	be.True(t, strings.Contains(got, "generic three word error"))
}

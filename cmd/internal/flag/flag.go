// Package flag provides the command flags handlers.
//
//nolint:exhaustruct_v5,ireturn
package flag

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bengarrett/retrotxtgo/convert"
	"github.com/bengarrett/retrotxtgo/fsys"
	"github.com/bengarrett/retrotxtgo/logs"
	"github.com/bengarrett/retrotxtgo/sample"
	"github.com/spf13/cobra"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

var (
	ErrInput = errors.New("empty default encoding")
	ErrNames = errors.New("ignoring [filenames]")
)

// GlobArgs expands any wildcards using the Go glob pattern matches.
// However, all directories are skipped, and any arguments that are not valid
// globs or filenames return an error.
func GlobArgs(args []string) []string {
	glob := func(s string) bool {
		return strings.ContainsAny(s, "*?[")
	}
	expanded := make([]string, 0, len(args))
	for _, arg := range args {
		if glob(arg) {
			matches, err := filepath.Glob(arg)
			if err != nil || len(matches) == 0 {
				expanded = append(expanded, arg)
				continue
			}
			before := len(expanded)
			for _, name := range matches {
				if st, err := os.Stat(name); err != nil || st.IsDir() {
					continue
				}
				expanded = append(expanded, name)
			}
			// edge case for only directory matching
			if len(expanded) == before {
				expanded = append(expanded, arg)
			}
			continue
		}
		// ignore dirs but handle bad paths to permit error results
		st, err := os.Stat(arg)
		if err == nil && st.IsDir() {
			continue
		}
		expanded = append(expanded, arg)
	}
	return expanded
}

// Args initializes the command arguments and flags.
func Args(cmd *cobra.Command, args ...string) (
	[]string, *convert.Convert, sample.Flags, error,
) {
	reset := []string{}
	converter := convert.Convert{}
	converter.Args = convert.Flag{
		Controls:  View().Controls,
		SwapChars: View().Swap,
		MaxWidth:  View().Width,
	}
	var err error
	converter.Args, err = setFlags(cmd, converter.Args)
	if err != nil {
		return nil, nil, sample.Flags{}, err
	}
	pipeOW, err := fsys.IsPipe()
	if err != nil {
		return nil, nil, sample.Flags{}, fmt.Errorf("flag args: %w", err)
	}
	if pipeOW {
		converter.Input.Encoding = unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
		if len(args) > 0 {
			warn := fmt.Errorf("%w for piped text", ErrNames)
			fmt.Fprintln(os.Stderr, logs.Sprint(warn))
		}
		args = reset
	} else {
		if err := Help(cmd, args...); err != nil {
			return nil, nil, sample.Flags{}, fmt.Errorf("flag args: %w", err)
		}
	}
	if len(args) == 0 {
		args = reset
	}
	// expand OS wildcard/glob patterns in the file arguments
	args = GlobArgs(args)
	inputsOW, err := InputOverride(cmd, "")
	if err != nil {
		return nil, nil, inputsOW, err
	}
	// despite this default cp437 encoding being set,
	// the results of the --input flag will be used
	// when provided in the inputsOW struct.
	if converter.Input.Encoding == nil {
		converter.Input.Encoding = Default()
	}
	return args, &converter, inputsOW, nil
}

// setFlags applies the flag arguments to a convert flag struct.
func setFlags(cmd *cobra.Command, flag convert.Flag) (convert.Flag, error) {
	const (
		controls  = "controls"
		swapChars = "swap-chars"
		width     = "width"
	)
	if cmd.Flags().Changed(controls) {
		ctrls, err := cmd.Flags().GetStringSlice(controls)
		if err != nil {
			return flag, fmt.Errorf("flag controls: %w", err)
		}
		flag.Controls = ctrls
	}
	if cmd.Flags().Changed(swapChars) {
		swaps, err := cmd.Flags().GetStringSlice(swapChars)
		if err != nil {
			return flag, fmt.Errorf("flag swap-chars: %w", err)
		}
		flag.SwapChars = swaps
	}
	if cmd.Flags().Changed(width) {
		i, err := cmd.Flags().GetInt(width)
		if err != nil {
			return flag, fmt.Errorf("flag width: %w", err)
		}
		flag.MaxWidth = i
	}
	return flag, nil
}

// Default returns a default encoding when the "input" flag is unused.
// If the input is a pipe, then the default encoding is UTF-16.
// Otherwise, the default encoding is CodePage437.
func Default() encoding.Encoding {
	pipeOW, err := fsys.IsPipe()
	if err != nil {
		logs.Fatal(err)
	}
	if pipeOW {
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
	}
	return charmap.CodePage437
}

// InputOverride applies the "input" encoding flag and the "original" bool flag.
func InputOverride(cmd *cobra.Command, fallback string) (sample.Flags, error) {
	none := sample.Flags{}
	if cmd == nil {
		return none, nil
	}
	const input, original = "input", "original"
	// handle encode flag or apply the default
	cp := cmd.Flags().Lookup(input)
	if cp == nil {
		return none, fmt.Errorf("%w: the input override flag lookup failed", ErrInput)
	}
	in, err := parseInput(cp.Changed, cp.Value.String(), fallback)
	// parse("input")
	if err != nil {
		if errors.Is(err, ErrInput) {
			return none, nil
		}
		return none, err
	}
	// handle the hidden original bool flag
	og := false
	l := cmd.Flags().Lookup(original)
	if l != nil && l.Changed {
		og = true
	}
	return sample.Flags{Input: in, Original: og}, nil
}

func parseInput(changed bool, value, fallback string) (encoding.Encoding, error) {
	name := fallback
	if changed {
		name = value
	}
	// 11-Aug-25, this was previously bugged with an OR statement,
	// it must always be an AND condition otherwise the logic will break.
	if name == "" && fallback == "" {
		return nil, ErrInput
	}
	ee, err := convert.Encoder(name)
	if err != nil {
		return ee, fmt.Errorf("flag parse input: %w", err)
	}
	return ee, nil
}

// EndOfFile reports whether end-of-file control flag was requested.
func EndOfFile(flags convert.Flag) bool {
	return slices.Contains(flags.Controls, "eof")
}

// Help will print the help and exit when no arguments are supplied.
func Help(cmd *cobra.Command, args ...string) error {
	if len(args) != 0 {
		return nil
	}
	return cmd.Help() //nolint:wrapcheck
}

// OpenSample returns the content of the named embed sample file given via an argument.
func OpenSample(name string, c *convert.Convert, f sample.Flags) ([]byte, error) {
	if ok := sample.Valid(name); !ok {
		return nil, nil
	}
	// return the sample with the original encoding
	if f.Original {
		p, err := sample.Open(name)
		if err != nil {
			return nil, fmt.Errorf("flag open sample: %w", err)
		}
		return p, nil
	}
	// return the sample with utf-8 encoding
	r, err := f.Open(c, name)
	if err != nil {
		return nil, fmt.Errorf("flag open sample: %w", err)
	}
	return []byte(string(r)), nil
}

// ReadArgument returns the content of argument supplied filepath, embed sample file or piped data.
func ReadArgument(arg string, c *convert.Convert, f sample.Flags) ([]byte, error) {
	// attempt to see if arg is a embed sample file request
	b, err := OpenSample(arg, c, f)
	if err != nil {
		return nil, err
	} else if b != nil {
		return b, nil
	}
	// the arg should be a filepath
	b, err = fsys.Read(arg)
	if err != nil {
		return nil, fmt.Errorf("flag read argument: %w", err)
	}
	return b, nil
}

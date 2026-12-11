// Package cmd handles the terminal interface, user flags and arguments.
//
//nolint:exhaustruct_v5
package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bengarrett/retrotxtgo/cmd/example"
	"github.com/bengarrett/retrotxtgo/cmd/internal/flag"
	"github.com/bengarrett/retrotxtgo/cmd/version"
	"github.com/bengarrett/retrotxtgo/logs"
	"github.com/bengarrett/retrotxtgo/meta"
	"github.com/gookit/color"
	"github.com/spf13/cobra"
)

var (
	ErrHide  = errors.New("could not hide the flag")
	ErrUsage = errors.New("command usage could not display")
)

// ID are the cobra command group IDs.
const (
	IDcodepage = "idcp"     // codepage group
	IDfile     = "idfile"   // file group
	IDsample   = "idsample" // sample group
)

// Cmd represents the base command when called without any subcommands.
var Cmd = base()

func base() *cobra.Command {
	s := "Convert and display legacy text files and ANSI art on modern terminals."
	l := `Retrotxt converts legacy text files and ANSI art to modern UTF-8 encoding,
making them display correctly on modern terminals.

Quick Start:
  Display a legacy text file:    ` + color.Info.Sprint(`retrotxt view file.txt`) + `
   or use the shortcut:          ` + color.Info.Sprint(`retrotxt file.txt`) + `
  Analyze file encoding:         ` + color.Info.Sprint(`retrotxt info file.txt`) + `
  List available code pages:     ` + color.Info.Sprint(`retrotxt list`) + `
  Browse sample files:           ` + color.Info.Sprint(`retrotxt example`) + `
  Convert hex to decimal:        ` + color.Info.Sprint(`retrotxt hex FF`) + `
  Convert decimal to hex:        ` + color.Info.Sprint(`retrotxt dec 255`) + `

Features:
  • Convert between legacy encodings and UTF-8
  • Display ANSI art with original colors and formatting
  • Analyze file encoding and metadata
  • View character tables for different code pages
  • Hexadecimal and decimal conversion utilities
  • Built-in sample files for demonstration and testing`
	expl := strings.Builder{}
	example.Cmd.String(&expl)
	return &cobra.Command{
		Use:     meta.Bin,
		Short:   s,
		Long:    l,
		Example: expl.String(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Do nothing other than print the help.
			// This func must remain otherwise root
			// command flags are ignored by Cobra.
			return flag.Help(cmd)
		},
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(ctx context.Context) error {
	const format = "cmd execute: %w"
	// disable the default "completion" command.
	Cmd.CompletionOptions.DisableDefaultCmd = true
	// hide the cobra introduced "help" command.
	// https://github.com/spf13/cobra/issues/587#issuecomment-810159087
	Cmd.SetHelpCommand(&cobra.Command{Hidden: true})
	// the help "command" is hidden, so it needs to be assigned to a
	// group otherwise it will display an empty "Additional Commands:".
	Cmd.SetHelpCommandGroupID(IDcodepage)
	// hide the cobra errors.
	Cmd.SilenceErrors = true // set to false to debug errors
	// build the version flag template only when -v / --version is requested.
	Cmd.Version = meta.String()
	if wantsVersion(os.Args[1:]) {
		s := strings.Builder{}
		if err := version.Template(ctx, &s); err != nil {
			return fmt.Errorf(format, err)
		}
		Cmd.SetVersionTemplate(s.String())
	}

	viewCmdShortcut()

	if errE := Cmd.Execute(); errE != nil {
		const minArgs = 2
		if len(os.Args) < minArgs {
			if errU := Cmd.Usage(); errU != nil {
				logs.FatalS(ErrUsage, errU, "rootCmd")
			}
		}
		args := ""
		if len(os.Args) > 1 {
			args = strings.Join(os.Args[1:], " ")
		}
		return fmt.Errorf("%w: %s %s", errE, meta.Bin, strings.TrimSpace(args))
	}
	return nil
}

func wantsVersion(args []string) bool {
	for _, a := range args {
		if a == "-v" || a == "--version" {
			return true
		}
	}
	return false
}

// viewCmdShortcut injects the "view" argument to the os command-line arguments
// on the following conditions:
//  1. no known subcommand is given
//  2. but a valid filename or glob pattern matching at least one file is given
//  3. the filename doesn't begin with "-"
//
// For example, running "retrotxt go.mod go.sum" will instead run as "retrotxt view go.mod go.sum".
// Glob patterns such as "retrotxt *.txt" will also trigger the shortcut when at least one file matches.
func viewCmdShortcut() {
	if len(os.Args) <= 1 {
		return
	}
	name := os.Args[1]
	if len(name) > 0 && name[0] == '-' {
		return
	}
	for _, c := range Cmd.Commands() {
		if strings.EqualFold(name, c.Name()) {
			return
		}
		for _, alias := range c.Aliases {
			if strings.EqualFold(name, alias) {
				return
			}
		}
	}
	// accept an exact file match
	if st, err := os.Stat(name); err == nil && !st.IsDir() { //nolint:gosec
		newArgs := make([]string, 0, len(os.Args)+1)
		newArgs = append(newArgs, os.Args[0], "view")
		newArgs = append(newArgs, os.Args[1:]...)
		os.Args = newArgs
		return
	}
	// accept a glob pattern that matches at least one regular file
	if matches, err := filepath.Glob(name); err == nil && len(matches) > 0 {
		for _, match := range matches {
			if st, err := os.Stat(match); err == nil && !st.IsDir() { //nolint:gosec
				newArgs := make([]string, 0, len(os.Args)+1)
				newArgs = append(newArgs, os.Args[0], "view")
				newArgs = append(newArgs, os.Args[1:]...)
				os.Args = newArgs
				return
			}
		}
	}
}

// Tester creates and hides a custom tester flag.
// It is its own function so it can also be applied to unit tests as well as init.
func Tester(c *cobra.Command) *cobra.Command {
	c.PersistentFlags().BoolVar(&flag.Cmd.Tester, "tester", false,
		"optional in-memory, tester config file")
	if err := c.PersistentFlags().MarkHidden("tester"); err != nil {
		logs.FatalS(ErrHide, err, "tester")
	}
	return c
}

func init() {
	Cmd = Tester(Cmd)
	c := &cobra.Group{ID: IDcodepage, Title: "Codepage Commands:"}
	f := &cobra.Group{ID: IDfile, Title: "File Commands:"}
	s := &cobra.Group{ID: IDsample, Title: "Sample Commands:"}
	Cmd.AddGroup(c, f, s)
	// create a version flag that only works on root.
	Cmd.LocalNonPersistentFlags().BoolP("version", "v", false, "")
}

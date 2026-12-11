package xud_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/xud"
	"github.com/nalgeon/be"
	"golang.org/x/text/encoding/charmap"
)

func ExampleEncoding() {
	fmt.Println(xud.XUserDefined1963)
	fmt.Println(xud.XUserDefined1965)
	fmt.Println(xud.XUserDefined1967)
	// Output: ASA X3.4 1963
	// ASA X3.4 1965
	// ANSI X3.4 1967/77/86
}

func ExampleName() {
	fmt.Println(xud.Name(xud.XUserDefined1963))
	fmt.Println(xud.Name(xud.XUserDefined1965))
	fmt.Println(xud.Name(xud.XUserDefined1967))
	// Output: ascii-63
	// ascii-65
	// ascii-67
}

func ExampleNumeric() {
	fmt.Println(xud.Numeric(xud.XUserDefined1963))
	fmt.Println(xud.Numeric(xud.XUserDefined1965))
	fmt.Println(xud.Numeric(xud.XUserDefined1967))
	// Output: 1963
	// 1965
	// 1967
}

func ExampleAlias() {
	fmt.Println(xud.Alias(xud.XUserDefined1963))
	fmt.Println(xud.Alias(xud.XUserDefined1965))
	fmt.Println(xud.Alias(xud.XUserDefined1967))
	// Output:
	//
	//
	// ansi
}

func ExampleChar() {
	const code = 94
	r := xud.Char(xud.XUserDefined1963, code)
	fmt.Printf("code %d is the rune %s (%v)\n", code, string(r), r)
	r = xud.Char(xud.XUserDefined1965, code)
	fmt.Printf("code %d is skipped (%v)\n", code, r)
	// Output: code 94 is the rune ↑ (8593)
	// code 94 is skipped (-1)
}

func TestCode7bit(t *testing.T) {
	t.Parallel()
	b := xud.Code7bit(nil)
	be.True(t, !b)
	b = xud.Code7bit(charmap.CodePage037)
	be.True(t, !b)
	b = xud.Code7bit(xud.XUserDefined1963)
	be.True(t, b)
}

func TestFootnote(t *testing.T) {
	t.Parallel()
	s := &strings.Builder{}
	xud.Footnote(s, xud.XUserDefined1963)
	find := strings.Contains(s.String(), "* ASA X3.4 1963")
	be.True(t, find)
}

func TestCharX3465(t *testing.T) {
	t.Parallel()
	const skip = int32(-1)
	r := xud.Char(xud.XUserDefined1965, 94)
	be.Equal(t, skip, r)
	r = xud.Char(xud.XUserDefined1965, 92)
	be.Equal(t, int32(126), r)
}

func TestCharX3467(t *testing.T) {
	t.Parallel()
	const skip = int32(-1)
	r := xud.Char(xud.XUserDefined1967, 94)
	be.Equal(t, skip, r)
	r = xud.Char(xud.XUserDefined1967, 130)
	be.Equal(t, int32(32), r)
}

func TestCodePage(t *testing.T) {
	t.Parallel()
	be.Equal(t, xud.CodePage("ascii-63"), xud.XUserDefined1963)
	be.Equal(t, xud.CodePage("1965"), xud.XUserDefined1965)
	be.Equal(t, xud.CodePage("ansi"), xud.XUserDefined1967)
	be.Equal(t, xud.CodePage("iso-8859-11"), xud.XUserDefinedISO11)
	be.True(t, xud.CodePage("unknown") == nil)
}

func TestISO885911(t *testing.T) {
	t.Parallel()
	be.Equal(t, xud.Name(xud.XUserDefinedISO11), "iso-8859-11")
	be.Equal(t, xud.Numeric(xud.XUserDefinedISO11), "11")
	be.Equal(t, xud.Alias(xud.XUserDefinedISO11), "iso885911")
	be.Equal(t, xud.Char(xud.XUserDefinedISO11, 0xA1), int32(-1))
	be.Equal(t, xud.Char(xud.XUserDefinedISO11, 0xDB), int32(-1))
	be.Equal(t, xud.Char(xud.XUserDefinedISO11, 65), int32(-1)) // ASCII skipped
}

func TestFootnote1965AndNil(t *testing.T) {
	t.Parallel()
	// nil writer should not panic
	xud.Footnote(nil, xud.XUserDefined1963)

	s := &strings.Builder{}
	xud.Footnote(s, xud.XUserDefined1965)
	be.True(t, strings.Contains(s.String(), "* ASA X3.4 1965"))
}

func TestCharX3463And65Edges(t *testing.T) {
	t.Parallel()
	// X3.4 1963
	be.Equal(t, xud.Char(xud.XUserDefined1963, 95), rune('←'))
	be.Equal(t, xud.Char(xud.XUserDefined1963, 128), rune(' '))
	be.Equal(t, xud.Char(xud.XUserDefined1963, 65), rune('A'))

	// X3.4 1965
	be.Equal(t, xud.Char(xud.XUserDefined1965, 26), rune(' '))
	be.Equal(t, xud.Char(xud.XUserDefined1965, 64), rune('`'))
	be.Equal(t, xud.Char(xud.XUserDefined1965, 96), rune('@'))
	be.Equal(t, xud.Char(xud.XUserDefined1965, 124), rune('¬'))
	be.Equal(t, xud.Char(xud.XUserDefined1965, 126), rune('|'))
	be.Equal(t, xud.Char(xud.XUserDefined1965, 128), rune(' '))
}

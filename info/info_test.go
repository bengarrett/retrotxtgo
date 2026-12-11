package info_test

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/info"
	"github.com/bengarrett/retrotxtgo/internal/mock"
	"github.com/bengarrett/retrotxtgo/sample"
)

func ExampleInfo() {
	s := strings.Builder{}
	_ = info.Info(&s, "testdata/example.txt", "text", false)
	for v := range strings.SplitSeq(s.String(), "\n") {
		if strings.Contains(v, "SHA256 checksum") {
			// Extract just the checksum part for the example
			parts := strings.Split(v, ": ")
			if len(parts) > 1 {
				fmt.Print(parts[1])
			}
		}
	}
	// Output: 4b187b0e6bc12541659eed5845d9dbe0914d4fc026f849bd03c255775a97d878
}

func ExampleMarshal() {
	s := strings.Builder{}
	_ = info.Marshal(&s, "testdata/example.txt", true, info.JSON)
	fmt.Printf("%d bytes and json? %t", len(s.String()), json.Valid([]byte(s.String())))
	// Output: 2345 bytes and json? true
}

func ExampleStream() {
	s := strings.Builder{}
	file, _ := os.Open("testdata/example.txt")

	b := make([]byte, 25)
	i, _ := file.Read(b)
	_ = info.Stream(&s, "text", b...)

	stdin := strings.Contains(s.String(), "n/a (stdin)")
	fmt.Printf("stdin? %t, %d bytes", stdin, i)
	// Output: stdin? true, 25 bytes
}

func rawData() []byte {
	b, err := sample.PlainText.ReadFile("plaintext/sauce.txt")
	if err != nil {
		log.Fatal(err)
	}
	return b
}

func TestMarshal(t *testing.T) {
	t.Parallel()
	tmp := mock.ByteExample()
	type args struct {
		filename string
		format   info.Format
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"empty", args{"", info.PlainText}, true},
		{"file not exist", args{"notexistingfile", info.JSON}, true},
		{"color", args{tmp, info.ColorText}, false},
		{"json", args{tmp, info.JSON}, false},
		{"json.min", args{tmp, info.JSONMin}, false},
		{"text", args{tmp, info.PlainText}, false},
		{"xml", args{tmp, info.XML}, false},
	}
	t.Run("", func(t *testing.T) {
		t.Parallel()
		t.Cleanup(func() {
			os.Remove(tmp)
		})
		for _, tt := range tests {
			var sb strings.Builder
			if err := info.Marshal(&sb, tt.args.filename, true, tt.args.format); (err != nil) != tt.wantErr {
				t.Errorf("Marshal(%q) error = %v, wantErr %v", tt.name, err, tt.wantErr)
			} else if !tt.wantErr && sb.Len() == 0 {
				t.Errorf("Marshal(%q) wrote empty output", tt.name)
			}
		}
	})
}

func TestStream(t *testing.T) {
	t.Parallel()
	type args struct {
		format string
		b      []byte
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"empty", args{}, false},
		{"empty xml", args{format: "xml"}, false},
		{"color", args{format: "c", b: rawData()}, false},
		{"text", args{format: "text", b: rawData()}, false},
		{"json", args{format: "json", b: rawData()}, false},
		{"json.min", args{format: "jm", b: rawData()}, false},
		{"xml", args{format: "x", b: rawData()}, false},
	}
	t.Run("", func(t *testing.T) {
		t.Parallel()
		for _, tt := range tests {
			var sb strings.Builder
			err := info.Stream(&sb, tt.args.format, tt.args.b...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Stream() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && sb.Len() == 0 {
				t.Errorf("Stream(%q) wrote empty output", tt.name)
			}
		}
	})
}

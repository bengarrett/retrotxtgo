package fsys_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bengarrett/retrotxtgo/fsys"
	"github.com/bengarrett/retrotxtgo/internal/tmp"
)

func ExampleUniqueName() {
	name := "retrotxtgo_uniquetest.txt"

	// Create a temporary 1 byte file in the temporary directory
	tmpFile, err := fsys.SaveTemp(tmp.File(name), []byte("x")...)
	if err != nil {
		log.Fatal(err)
	}
	defer os.Remove(tmpFile)

	// Use UniqueName to find a new unique filename
	// so not to conflict with the previously saved file
	u, err := fsys.UniqueName(tmpFile)
	if err != nil {
		log.Print(err)
		return
	}

	// In Linux the new name will be retrotxtgo_uniquetest_1.txt
	// In Windows the name be retrotxtgo_uniquetest (1).txt
	newName := filepath.Base(u)

	// As the new unique names vary based on the host operating system
	// Compare the name lengths to confirm the creation of a new filename
	unique := bool(len(newName) > len(name))
	fmt.Fprint(os.Stdout, unique)
	// Output: true
}

func TestInsertZip_NilWriter(t *testing.T) {
	t.Parallel()
	err := fsys.InsertZip(nil, "any.txt")
	if !errors.Is(err, fsys.ErrWriter) {
		t.Errorf("InsertZip(nil, ...) = %v, want %v", err, fsys.ErrWriter)
	}
}

func TestZipCreate(t *testing.T) {
	t.Parallel()

	srcDir := t.TempDir()
	outDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(srcDir, "hello.txt"), []byte("hello zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, ".hidden"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "empty.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, overwrite := range []bool{false, true} {
		name := "unique"
		if overwrite {
			name = "overwrite"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			zipPath := filepath.Join(outDir, name+".zip")
			var status bytes.Buffer
			z := &fsys.Zip{
				Name:      zipPath,
				Root:      srcDir,
				Comment:   "test archive",
				Overwrite: overwrite,
				Writer:    &status,
			}
			if err := z.Create(); err != nil {
				t.Fatalf("Zip.Create() error = %v", err)
			}
			if !strings.Contains(status.String(), "created zip file:") {
				t.Errorf("expected status message in Writer, got %q", status.String())
			}

			r, err := zip.OpenReader(zipPath)
			if err != nil {
				t.Fatalf("zip.OpenReader(%q) error = %v", zipPath, err)
			}
			defer r.Close()

			if r.Comment != "test archive" {
				t.Errorf("zip comment = %q, want %q", r.Comment, "test archive")
			}
			if len(r.File) != 1 || r.File[0].Name != "hello.txt" {
				t.Fatalf("zip files = %v, want only [hello.txt]", r.File)
			}
			rc, err := r.File[0].Open()
			if err != nil {
				t.Fatal(err)
			}
			defer rc.Close()
			got, err := io.ReadAll(rc)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != "hello zip" {
				t.Errorf("hello.txt content = %q, want %q", string(got), "hello zip")
			}
		})
	}
}

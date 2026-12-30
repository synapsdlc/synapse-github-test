package core

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The packages of the standard library that the core may import
// (ADR-0006). A package enters this list in the change that needs it.
// os, os/exec, io/fs, syscall and net with everything below it never
// enter it.
var allowedInTheCore = map[string]bool{
	"bytes":           true,
	"encoding/base64": true,
	"encoding/binary": true,
	"encoding/hex":    true,
	"errors":          true,
	"fmt":             true,
	"sort":            true,
	"strconv":         true,
	"strings":         true,
	"unicode/utf8":    true,
}

const corePath = "javafreedom.org/synapsdlc/internal/core"

// outsideTheBorder returns the imports of the Go files below dir,
// tests left out, that the core may not have.
func outsideTheBorder(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !allowedInTheCore[name] && name != corePath && !strings.HasPrefix(name, corePath+"/") {
				found = append(found, path+" imports "+name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestTheCoreKeepsItsBorder(t *testing.T) {
	for _, breach := range outsideTheBorder(t, ".") {
		t.Error(breach)
	}
}

// The border test is tested itself: a package that breaks the border
// fails it, and one that keeps it does not.
func TestTheBorderTestFindsABreach(t *testing.T) {
	if got := outsideTheBorder(t, filepath.Join("testdata", "border", "inside")); len(got) != 0 {
		t.Errorf("a package inside the border fails: %v", got)
	}
	got := outsideTheBorder(t, filepath.Join("testdata", "border", "outside"))
	if len(got) != 1 || !strings.HasSuffix(got[0], " imports os") {
		t.Errorf("a package that imports os gives %v", got)
	}
}

func TestTheListOfTheBorderHoldsNoToolOfTheOutside(t *testing.T) {
	for name := range allowedInTheCore {
		for _, never := range []string{"os", "io/fs", "syscall", "net"} {
			if name == never || strings.HasPrefix(name, never+"/") {
				t.Errorf("%s is on the list of the core", name)
			}
		}
	}
}

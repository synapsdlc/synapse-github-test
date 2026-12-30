package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// No document, job or script of the tree names the maintainer's own
// machines, an address of a private network, a home directory, a
// token or a key (docs/publication.md, section 6). The forms are
// those of scripts/internal-hints.txt, which the script that reads
// the history uses as well. The sources in Go are not read: their
// tests build paths and hosts of their own.
func TestTheTreeNamesNothingInternal(t *testing.T) {
	top := filepath.Join("..", "..")
	var forms []*regexp.Regexp
	list, err := os.ReadFile(filepath.Join(top, "scripts", "internal-hints.txt")) //nolint:gosec // G304: a file of the tree.
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(list), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			forms = append(forms, regexp.MustCompile(line))
		}
	}
	if len(forms) == 0 {
		t.Fatal("scripts/internal-hints.txt names no form")
	}
	read := 0
	err = filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if name == ".git" || name == ".cache" {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || strings.HasSuffix(name, ".go") || path == filepath.Join(top, "scripts", "internal-hints.txt") {
			return nil
		}
		file, err := os.Open(path) //nolint:gosec // G304: a file of the tree.
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		read++
		lines := bufio.NewScanner(file)
		lines.Buffer(make([]byte, 1<<20), 1<<20)
		for n := 1; lines.Scan(); n++ {
			for _, form := range forms {
				if form.MatchString(lines.Text()) {
					t.Errorf("%s:%d has the form %s:\n%s", path, n, form, lines.Text())
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 20 {
		t.Errorf("only %d files were read: the test does not stand at the top of the tree", read)
	}
}

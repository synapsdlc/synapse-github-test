package checkcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A check that still runs can put a link where a directory of its
// place was, while the place is removed. The removal changes nothing
// outside the place: not a file, and not the rights of a directory
// (the attack before release 1.1.0).

// outside makes directories that are not of a place, with rights the
// person chose.
func outside(t *testing.T) (string, func() string) {
	t.Helper()
	top := filepath.Join(t.TempDir(), "outside")
	dirs := []string{top, filepath.Join(top, "sub"), filepath.Join(top, "sub", "deeper")}
	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0o755); err != nil { //nolint:gosec // G301: rights that the removal would change.
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o755); err != nil { //nolint:gosec // G302: as above.
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(top, "sub", "file"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	return top, func() string {
		state := ""
		for _, dir := range dirs {
			info, err := os.Lstat(dir)
			if err != nil {
				return err.Error()
			}
			state += fmt.Sprintf("%o ", info.Mode().Perm())
		}
		if _, err := os.Lstat(filepath.Join(top, "sub", "file")); err != nil {
			state += "and the file is gone"
		}
		return state
	}
}

// swapping puts a link to target in the place of each of many
// directories below dir, again and again, until the returned function
// is called.
func swapping(t *testing.T, dir, target string) func() {
	t.Helper()
	type pair struct{ dir, link, aside string }
	var pairs []pair
	for i := range 32 {
		p := pair{filepath.Join(dir, fmt.Sprintf("d%02d", i)), filepath.Join(dir, fmt.Sprintf("l%02d", i)), filepath.Join(dir, fmt.Sprintf("a%02d", i))}
		if err := os.Mkdir(p.dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p.link); err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, p)
	}
	var stop atomic.Bool
	var done sync.WaitGroup
	done.Add(1)
	go func() {
		defer done.Done()
		for !stop.Load() {
			for _, p := range pairs {
				// What cannot be renamed is gone already.
				_ = os.Rename(p.dir, p.aside)
				_ = os.Rename(p.link, p.dir)
				_ = os.Rename(p.dir, p.link)
				_ = os.Rename(p.aside, p.dir)
			}
		}
	}()
	return func() { stop.Store(true); done.Wait() }
}

func TestRemovingAPlaceChangesNothingOutside(t *testing.T) {
	for name, remove := range map[string]func(t *testing.T, p *Place, environ []string){
		"by its own run": func(_ *testing.T, p *Place, _ []string) {
			time.Sleep(time.Millisecond)
			p.Remove()
		},
		"by the next run, after its own was killed": func(t *testing.T, p *Place, environ []string) {
			_ = p.held.Close() // the lock ends with the process
			next, err := NewPlace(environ, "clone")
			if err != nil {
				t.Fatal(err)
			}
			next.Remove()
		},
	} {
		t.Run(name, func(t *testing.T) {
			for round := range 100 {
				target, state := outside(t)
				before := state()
				environ := []string{"XDG_CACHE_HOME=" + t.TempDir()}
				p, err := NewPlace(environ, "clone")
				if err != nil {
					t.Fatal(err)
				}
				stop := swapping(t, p.Merge, target)
				remove(t, p, environ)
				stop()
				if after := state(); after != before {
					t.Fatalf("round %d: the directories outside the place had the rights %s, and now %s", round, before, after)
				}
			}
		})
	}
}

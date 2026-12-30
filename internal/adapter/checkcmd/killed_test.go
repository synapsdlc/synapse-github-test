package checkcmd

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// What a run that was killed leaves below the cache: the next run of
// the same clone removes it. A place that a process still holds, the
// place of another clone and what a link points to stay.

// leftover makes what a killed run leaves: a place with a merge
// result in which the check took the right to write from a directory.
func leftover(t *testing.T, cache, name string) string {
	t.Helper()
	dir := filepath.Join(cache, "synapse", "check", name)
	deep := filepath.Join(dir, "merge", "deep")
	if err := os.MkdirAll(deep, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "file"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(deep, 0o500); err != nil { //nolint:gosec // G302: what a check may leave.
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(deep, 0o700) }) //nolint:gosec // G302: so that the test can remove it.
	return dir
}

func there(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestWhatAKilledRunLeftIsRemoved(t *testing.T) {
	cache := t.TempDir()
	old := leftover(t, cache, "clone-1234")
	older := leftover(t, cache, "clone-5678")
	p, err := NewPlace([]string{"XDG_CACHE_HOME=" + cache}, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Remove()
	for _, dir := range []string{old, older} {
		if there(dir) {
			t.Errorf("%s, which no process holds, is still there", dir)
		}
	}
	if !there(p.Merge) {
		t.Errorf("the place of this run, %s, is not there", p.Merge)
	}
}

func TestThePlaceOfAnotherCloneStays(t *testing.T) {
	cache := t.TempDir()
	other := leftover(t, cache, "other-1234")
	longer := leftover(t, cache, "clone2-1234")
	file := filepath.Join(cache, "synapse", "check", "clone")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := NewPlace([]string{"XDG_CACHE_HOME=" + cache}, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Remove()
	for _, path := range []string{other, longer, file} {
		if !there(path) {
			t.Errorf("%s is not of this clone and was removed", path)
		}
	}
}

func TestAPlaceThatARunHoldsStays(t *testing.T) {
	environ := []string{"XDG_CACHE_HOME=" + t.TempDir()}
	first, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	if !there(first.Merge) {
		t.Errorf("the place %s of a run that goes on was removed by the next", first.Merge)
	}
	// A place that its run removed is held by nobody, and so is its
	// name where another run makes it anew.
	first.Remove()
	if there(filepath.Dir(first.Merge)) {
		t.Fatalf("%s is still there after Remove", filepath.Dir(first.Merge))
	}
	if !there(second.Merge) {
		t.Errorf("the place %s of the second run went with the first", second.Merge)
	}
	second.Remove()
}

// A link among the places is not followed: what it points to is not
// of a run and stays.
func TestALinkAmongThePlacesIsNotFollowed(t *testing.T) {
	cache, elsewhere := t.TempDir(), t.TempDir()
	kept := filepath.Join(elsewhere, "merge", "kept")
	if err := os.MkdirAll(filepath.Dir(kept), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(kept, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(kept), 0o500); err != nil { //nolint:gosec // G302: a directory the removal would open.
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(kept), 0o700) }) //nolint:gosec // G302: so that the test can remove it.
	base := filepath.Join(cache, "synapse", "check")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "clone-1234")
	if err := os.Symlink(elsewhere, link); err != nil {
		t.Fatal(err)
	}
	p, err := NewPlace([]string{"XDG_CACHE_HOME=" + cache}, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Remove()
	if !there(kept) {
		t.Errorf("%s, which a link among the places points to, was removed", kept)
	}
	if info, err := os.Stat(filepath.Dir(kept)); err != nil || info.Mode().Perm() != 0o500 {
		t.Errorf("the directory a link points to was changed: %v, %v", info.Mode().Perm(), err)
	}
	if there(link) {
		t.Errorf("the link %s is still among the places", link)
	}
}

// holdAPlace is what the test below runs as another process: it makes
// a place, names it and waits to be killed.
const holdAPlace = "SYNAPSE_TEST_HOLD_A_PLACE"

func TestMain(m *testing.M) {
	if cache := os.Getenv(holdAPlace); cache != "" {
		p, err := NewPlace([]string{"XDG_CACHE_HOME=" + cache}, "clone")
		if err != nil {
			os.Exit(1)
		}
		_, _ = os.Stdout.WriteString(p.Merge + "\n")
		select {}
	}
	os.Exit(m.Run())
}

func TestTheRunOfAKilledProcessIsRemoved(t *testing.T) {
	cache := t.TempDir()
	environ := []string{"XDG_CACHE_HOME=" + cache}
	held := exec.Command(os.Args[0]) //nolint:gosec // G204: this test binary.
	held.Env = append(os.Environ(), holdAPlace+"="+cache)
	out, err := held.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := held.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = held.Process.Kill(); _ = held.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("the other process made no place: %v", err)
	}
	merge := strings.TrimSpace(line)

	beside, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	beside.Remove()
	if !there(merge) {
		t.Fatalf("the place %s of a process that runs was removed", merge)
	}

	if err := held.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = held.Wait()
	if !there(merge) {
		t.Fatalf("the killed process left nothing at %s: the test tries nothing", merge)
	}
	after, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer after.Remove()
	if there(filepath.Dir(merge)) {
		t.Errorf("%s, the place of a killed process, is still there", filepath.Dir(merge))
	}
}

// Package checkcmd is the adapter that runs the check a rule file
// names (M5, PDR-0004).
package checkcmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"javafreedom.org/synapsdlc/internal/core"
)

// Place is where one run of the check happens: a new directory below
// the person's cache that holds nothing of an earlier run. Merge is
// the directory for the merge result, in which the check runs.
//
// The run holds its place by a lock on the directory, which ends
// with the process however it ends. So a later run can tell a place
// that a killed run left from one that is in use.
type Place struct {
	dir   string
	held  *os.File
	Merge string
}

// NewPlace makes the place of one run, and removes the places of
// earlier runs that no process holds. The environment says where the
// cache of the person is; name tells the runs of one clone from those
// of another, and only the places of that name are removed.
func NewPlace(environ []string, name string) (*Place, error) {
	base := value(environ, "XDG_CACHE_HOME")
	if base == "" {
		home := value(environ, "HOME")
		if home == "" {
			return nil, errors.New("neither XDG_CACHE_HOME nor HOME says where the directory of the check goes")
		}
		base = filepath.Join(home, ".cache")
	}
	base = filepath.Join(base, "synapse", "check")
	//nolint:gosec // G703: the cache of the person, as their environment names it.
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, err
	}
	// The directory is the person's own. A link in its place, which
	// somebody else may have put there, would send the merge result
	// elsewhere.
	for _, dir := range []string{filepath.Dir(base), base} {
		//nolint:gosec // G703: the cache of the person, as their environment names it.
		if info, err := os.Lstat(dir); err != nil {
			return nil, err
		} else if !info.IsDir() {
			return nil, fmt.Errorf("%s is no directory; the directory of the check is not made through a link", dir)
		}
	}
	removeLeft(base, name+"-")
	// A run that removes what was left may take a directory between
	// its making and its lock; then this run makes another.
	var err error
	for range 8 {
		var p *Place
		if p, err = newPlace(base, name+"-"); err == nil {
			return p, nil
		}
	}
	return nil, err
}

func newPlace(base, prefix string) (*Place, error) {
	dir, err := os.MkdirTemp(base, prefix)
	if err != nil {
		return nil, err
	}
	held, got := hold(dir)
	if !got {
		return nil, fmt.Errorf("the new directory %s was taken by another run", dir)
	}
	p := &Place{dir: dir, held: held, Merge: filepath.Join(dir, "merge")}
	// The directory that is held is the one at this path: another run
	// has not removed it before the lock.
	at, err := os.Lstat(dir) //nolint:gosec // G703: a new directory below the cache of the person.
	if err == nil {
		var info os.FileInfo
		if info, err = held.Stat(); err == nil && !os.SameFile(at, info) {
			err = fmt.Errorf("the new directory %s was replaced", dir)
		}
	}
	if err == nil {
		err = os.Mkdir(p.Merge, 0o700) //nolint:gosec // G703: a new directory below that cache.
	}
	if err != nil {
		p.Remove()
		return nil, err
	}
	return p, nil
}

// hold opens a directory and takes the lock of a run on it, without
// waiting. A link at the path is not followed. The lock is not passed
// on to the check: it ends with synapse.
func hold(dir string) (*os.File, bool) {
	//nolint:gosec // G304, G703: a place below the cache of the person.
	f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, false
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil { //nolint:gosec // G115: a file descriptor.
		_ = f.Close()
		return nil, false
	}
	return f, true
}

// removeLeft removes the places with this prefix that no process
// holds: what a run left that was killed. A link among them is
// removed and not followed. What cannot be removed stays for the next
// run.
func removeLeft(base, prefix string) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		path := filepath.Join(base, entry.Name())
		if entry.Type()&os.ModeSymlink != 0 {
			_ = os.Remove(path) //nolint:gosec // G703: an entry of the directory of the checks.
			continue
		}
		if held, got := hold(path); got {
			remove(path, held)
			_ = held.Close()
		}
	}
}

// Remove removes the place with everything the check left in it.
func (p *Place) Remove() {
	remove(p.dir, p.held)
	_ = p.held.Close()
}

// remove removes the directory that is held, with what is in it. A
// check that was not stopped, because its run was killed, may put a
// link where a directory was while this goes on. So nothing is done
// by a path that such a link could lead out of the place: the place
// is opened as a root, which no path leaves, and it is the directory
// that is held, not another one that took its name.
func remove(dir string, held *os.File) {
	root, err := os.OpenRoot(dir) //nolint:gosec // G703: a place below the cache of the person.
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	at, err := root.Stat(".")
	if err != nil {
		return
	}
	if info, err := held.Stat(); err != nil || !os.SameFile(at, info) {
		return
	}
	// The check may have taken the right to write from a directory.
	// The walk names a directory before it reads it.
	_ = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, _ error) error {
		if entry != nil && entry.IsDir() {
			_ = root.Chmod(path, 0o700)
		}
		return nil
	})
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return
	}
	for _, entry := range entries {
		_ = root.RemoveAll(entry.Name())
	}
	// What stays is found by the person in their cache. Where a link
	// took the name of the place by now, the link is removed.
	_ = os.Remove(dir) //nolint:gosec // G703: as above.
}

// Command returns the check with every word that names a file or a
// directory of the target replaced by the path of its copy, written beside the merge
// result where the check cannot have changed it. An option keeps its
// name before the path.
func (p *Place) Command(check []string, files []core.CheckFile) ([]string, error) {
	command := append([]string(nil), check...)
	for _, f := range files {
		name := filepath.Join(p.dir, "target", filepath.FromSlash(f.Path))
		if f.Directory {
			if err := os.MkdirAll(name, 0o700); err != nil {
				return nil, err
			}
			for _, in := range f.Inside {
				if !filepath.IsLocal(filepath.FromSlash(in.Path)) {
					return nil, fmt.Errorf("the directory %s of the target holds the name %q", f.Path, in.Path)
				}
				if err := write(filepath.Join(name, filepath.FromSlash(in.Path)), in.Content, in.Executable); err != nil {
					return nil, err
				}
			}
		} else if err := write(name, f.Content, f.Executable); err != nil {
			return nil, err
		}
		command[f.Word] = f.Before + name
	}
	return command, nil
}

// write writes a file of the target with the directories above it.
func write(name string, content []byte, executable bool) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	perm := os.FileMode(0o600)
	if executable {
		perm = 0o700
	}
	return os.WriteFile(name, content, perm)
}

// grace is how long a run waits for the output of a process that
// left the group of the check, before it reads no more.
const grace = 2 * time.Second

// Run runs the command in the merge result and says whether it
// passed. The command gets the environment without the socket of
// ssh-agent, so that code of the branch cannot ask the agent for a
// signature, and no input. What it writes goes to out as plain text:
// a byte that steers a terminal is replaced, so that the check cannot
// rewrite what the person was shown.
//
// The check is a process group of its own. When the command has
// ended, or a signal asks synapse to end, every process of the group
// is stopped, so that the check leaves nothing running. A process
// that left the group is not stopped, and what it writes later is
// not read: nothing is written to out after Run has returned.
func (p *Place) Run(command, environ []string, out io.Writer) (bool, error) {
	if len(command) == 0 {
		return false, errors.New("the rule file names no check")
	}
	program, found := lookUp(command[0], environ)
	if !found {
		return false, fmt.Errorf("the program %s of the check is not installed", command[0])
	}
	read, write, err := os.Pipe()
	if err != nil {
		return false, err
	}
	cmd := exec.Command(program, command[1:]...) //nolint:gosec // G204: the check of the judging configuration.
	cmd.Dir = p.Merge
	cmd.Env = []string{}
	for _, v := range environ {
		if !strings.HasPrefix(v, "SSH_AUTH_SOCK=") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Stdout, cmd.Stderr = write, write
	// A session of its own: the check has no terminal to write to
	// around the filter below, and it is a process group as well.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	// The terminal sends its signals to the group of synapse alone. A
	// quit and a broken pipe would end synapse without a word and
	// leave the check running.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGPIPE)
	defer signal.Stop(signals)

	err = cmd.Start()
	_ = write.Close() // the processes of the check hold the other ends
	if err != nil {
		_ = read.Close()
		return false, err
	}
	stop := func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

	copied := make(chan struct{})
	var unwritten error
	go func() {
		filter := &plainText{to: out}
		// A read that fails is the end of the output: Run closes the
		// pipe on a process that still holds it. Only a write counts.
		_, _ = io.Copy(filter, read)
		if unwritten = filter.failed; unwritten == nil {
			unwritten = filter.end()
		} else {
			// Nobody reads the check any more: it ends here, and what
			// it still writes is read, so that it does not wait.
			stop()
			_, _ = io.Copy(io.Discard, read)
		}
		close(copied)
	}()
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()

	var asked os.Signal
	select {
	case err = <-ended:
	case asked = <-signals:
		stop()
		err = <-ended
	}
	stop()
	select {
	case <-copied:
	case <-time.After(grace):
	}
	_ = read.Close() // ends the copy where a process still holds the output
	<-copied

	if asked != nil {
		return false, fmt.Errorf("the check was stopped: synapse got the signal %q", asked)
	}
	if unwritten != nil {
		return false, fmt.Errorf("the check was stopped: its output could not be written: %w", unwritten)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return false, nil
	}
	return err == nil, err
}

// plainText passes text on as UTF-8 and writes a question mark for
// what would steer a terminal or mislead a reader: every control
// character but the line feed and the tab, also those of more than
// one byte, the characters that turn the direction of text, and
// bytes that are no UTF-8.
type plainText struct {
	to     io.Writer
	rest   []byte // the start of a character whose end has not come yet
	failed error  // why the text could not be passed on
}

func (p *plainText) Write(data []byte) (int, error) {
	text := append(p.rest, data...)
	clean := make([]byte, 0, len(text))
	for len(text) > 0 {
		if !utf8.FullRune(text) {
			break
		}
		r, size := utf8.DecodeRune(text)
		if r == utf8.RuneError && size == 1 || steers(r) {
			clean = append(clean, '?')
		} else {
			clean = append(clean, text[:size]...)
		}
		text = text[size:]
	}
	p.rest = append([]byte(nil), text...)
	if _, err := p.to.Write(clean); err != nil {
		p.failed = err
		return 0, err
	}
	return len(data), nil
}

// end writes what is left of a character that never ended.
func (p *plainText) end() error {
	if len(p.rest) == 0 {
		return nil
	}
	_, err := p.to.Write(bytes.Repeat([]byte{'?'}, len(p.rest)))
	p.rest = nil
	return err
}

func steers(r rune) bool {
	switch {
	case r == '\n' || r == '\t':
		return false
	case r < 0x20 || r >= 0x7f && r <= 0x9f:
		return true
	}
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r)
}

func value(environ []string, name string) string {
	found := ""
	for _, v := range environ {
		if rest, ok := strings.CutPrefix(v, name+"="); ok {
			found = rest
		}
	}
	return found
}

// lookUp finds a program as a shell would: a name with a slash is
// taken as it is, another is looked up in the directories of PATH in
// the environment the command gets, never in the directory it runs in.
func lookUp(program string, environ []string) (string, bool) {
	if strings.ContainsRune(program, filepath.Separator) {
		return program, true
	}
	for _, dir := range filepath.SplitList(value(environ, "PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		name := filepath.Join(dir, program)
		if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return name, true
		}
	}
	return "", false
}

// Installed says whether a program stands in the path of the
// environment.
func Installed(program string, environ []string) bool {
	_, found := lookUp(program, environ)
	return found
}

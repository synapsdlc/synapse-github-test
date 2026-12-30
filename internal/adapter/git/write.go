package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CommonDir returns the directory that holds the clone's own
// configuration.
func (r *Repository) CommonDir() string { return r.common }

// writer names who writes an object that synapse makes.
func writer(name string) []string {
	return []string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + name,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + name,
	}
}

func (r *Repository) gitAs(name string, stdin []byte, args ...string) (string, error) {
	cmd := r.command(args...)
	cmd.Env = append(cmd.Env, writer(name)...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &gitError{args: args, err: err, stderr: strings.TrimSpace(stderr.String())}
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// PresumedMerge writes the merge of second into first as Git's own
// merge makes it, as a commit that stands on no ref, and returns its
// id. Where the two do not merge without a conflict, it returns the
// paths in conflict and writes no commit.
//
// The merge is made from the objects alone. A clone can name a merge
// driver, a program, for a path, by its configuration and its
// attributes; so Git merges in a Git directory of its own that holds
// no setting and no attribute, and reads and writes the objects of
// the clone.
func (r *Repository) PresumedMerge(first, second string) (string, []string, error) {
	out, err := r.mergeTree(first, second)
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return "", nil, err
	}
	fields := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if err != nil {
		return "", fields[1:], nil
	}
	id, err := r.gitAs("synapse", []byte("The presumed merge\n"), "-c", "i18n.commitEncoding=UTF-8", "commit-tree", "--no-gpg-sign", "-p", first, "-p", second, "-F", "-", fields[0])
	return id, nil, err
}

// mergeTree runs git merge-tree on two commits, named by their ids,
// in an empty Git directory that shares the objects of the clone.
func (r *Repository) mergeTree(first, second string) ([]byte, error) {
	length, err := r.IDLength()
	if err != nil {
		return nil, err
	}
	format := "sha1"
	if length == 64 {
		format = "sha256"
	}
	dir, err := os.MkdirTemp("", "synapse-merge-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	run := func(args ...string) ([]byte, error) {
		//nolint:gosec // G204: the program is git, and its arguments are the adapter's own.
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(environ(), "GIT_OBJECT_DIRECTORY="+filepath.Join(r.common, "objects"))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return out, &gitError{args: args, err: err, stderr: strings.TrimSpace(stderr.String())}
		}
		return out, nil
	}
	if _, err := run("init", "--quiet", "--bare", "--template=", "--object-format="+format, "."); err != nil {
		return nil, err
	}
	return run("--git-dir=.", "-c", "core.commitGraph=false", "merge-tree", "--write-tree", "--no-messages", "--name-only", "-z",
		"--allow-unrelated-histories", first, second)
}

// Links returns the symbolic links of a tree, each path with what it
// points to, and the paths that are submodules.
func (r *Repository) Links(tree string) (map[string]string, map[string]bool, error) {
	out, err := r.git(nil, "ls-tree", "-r", "-z", "--full-tree", tree)
	if err != nil {
		return nil, nil, err
	}
	links, modules := map[string]string{}, map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		head, path, ok := strings.Cut(line, "\t")
		fields := strings.Fields(head)
		if ok && len(fields) == 3 && fields[0] == "160000" {
			modules[path] = true
		}
		if !ok || len(fields) != 3 || fields[0] != "120000" {
			continue
		}
		_, data, found, err := r.Object(fields[2])
		if err != nil {
			return nil, nil, err
		}
		if !found {
			return nil, nil, fmt.Errorf("the repository lacks the object %s", fields[2])
		}
		links[path] = string(data)
	}
	return links, modules, nil
}

// Export writes the files of a tree into dir, which holds nothing
// yet, from the objects alone: no setting of the clone, no attribute
// and no filter changes a byte, and nothing is left out. A symbolic
// link is written as one; a submodule is an empty directory.
func (r *Repository) Export(tree, dir string) error {
	out, err := r.git(nil, "ls-tree", "-r", "-z", "--full-tree", tree)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if line == "" {
			continue
		}
		head, path, ok := strings.Cut(line, "\t")
		fields := strings.Fields(head)
		if !ok || len(fields) != 3 {
			return fmt.Errorf("git ls-tree wrote %q", line)
		}
		for _, part := range strings.Split(path, "/") {
			if part == "" || part == "." || part == ".." || strings.EqualFold(part, ".git") {
				return fmt.Errorf("the tree %s holds the path %q, which no directory takes", tree, path)
			}
		}
		name := filepath.Join(dir, filepath.FromSlash(path))
		if err := directoriesBelow(dir, filepath.Dir(filepath.FromSlash(path))); err != nil {
			return err
		}
		mode, id := fields[0], fields[2]
		if mode == "160000" {
			if err := os.Mkdir(name, 0o700); err != nil {
				return err
			}
			continue
		}
		_, data, found, err := r.Object(id)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("the repository lacks the object %s", id)
		}
		if mode == "120000" {
			if err := os.Symlink(string(data), name); err != nil {
				return err
			}
			continue
		}
		perm := os.FileMode(0o600)
		if mode == "100755" {
			perm = 0o700
		}
		if err := writeNew(name, data, perm); err != nil {
			return err
		}
	}
	return nil
}

// directoriesBelow makes the directories of a path below dir, one by
// one, and goes through nothing that is no directory. Two names of a
// tree can be one name for a file system that folds case or the form
// of a character: a symbolic link written under the one would then
// stand in the way of the other and lead the writing out of dir.
func directoriesBelow(dir, path string) error {
	if path == "." {
		return nil
	}
	at := dir
	for _, part := range strings.Split(path, string(os.PathSeparator)) {
		at = filepath.Join(at, part)
		info, err := os.Lstat(at)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if err := os.Mkdir(at, 0o700); err != nil {
				return err
			}
		case err != nil:
			return err
		case !info.IsDir():
			return fmt.Errorf("%s is no directory: two names of the tree are one name here, and the merge result is not written through it", at)
		}
	}
	return nil
}

// writeNew writes a file that is not there yet.
func writeNew(name string, data []byte, perm os.FileMode) error {
	out, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm) //nolint:gosec // G304: a path below the directory of the caller.
	if err != nil {
		return err
	}
	if _, err := out.Write(data); err != nil {
		_ = out.Close() // the write failed already
		return err
	}
	return out.Close()
}

// TreeOf returns the tree of a commit.
func (r *Repository) TreeOf(commit string) (string, error) {
	return r.gitAs("synapse", nil, "rev-parse", "--verify", "--end-of-options", commit+"^{tree}")
}

// WriteApproval writes an empty commit with the message on top of a
// commit, with git commit-tree, and returns its id (section 3). No
// ref names it yet.
func (r *Repository) WriteApproval(parent, approver string, message []byte) (string, error) {
	tree, err := r.TreeOf(parent)
	if err != nil {
		return "", err
	}
	return r.gitAs(approver, message, "-c", "i18n.commitEncoding=UTF-8", "commit-tree", "--no-gpg-sign", "-p", parent, "-F", "-", tree)
}

// MoveBranch moves a branch from one commit to another, and fails
// where the branch does not stand at the first any more.
func (r *Repository) MoveBranch(ref, to, from string) error {
	_, err := r.gitAs("synapse", nil, "update-ref", "-m", "synapse approve", ref, to, from)
	return err
}

// Head returns the branch that HEAD names and the commit it stands
// at. The ref is empty where HEAD names no branch, and the commit
// where the branch has none yet.
func (r *Repository) Head() (ref, commit string, err error) {
	out, err := r.git(nil, "symbolic-ref", "-q", "HEAD")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "", "", nil
		}
		return "", "", err
	}
	ref = strings.TrimSuffix(string(out), "\n")
	commit, _, err = r.Ref(ref)
	return ref, commit, err
}

// TopLevel returns the working tree of the repository.
func (r *Repository) TopLevel() (string, error) {
	return r.gitAs("synapse", nil, "rev-parse", "--path-format=absolute", "--show-toplevel")
}

// File is a regular file of a tree, by its path from the top.
type File struct {
	Path    string
	Content []byte
}

// blobs writes the files as objects and returns the arguments that
// add them to an index.
func (r *Repository) blobs(files []File) ([]string, error) {
	args := []string{"update-index", "--add"}
	for _, f := range files {
		id, err := r.gitAs("synapse", f.Content, "hash-object", "-w", "--stdin")
		if err != nil {
			return nil, err
		}
		args = append(args, "--cacheinfo", "100644,"+id+","+f.Path)
	}
	return args, nil
}

// WriteRoot writes the root of a line, signed with Git by the key
// (PDR-0005): a commit that holds the files, without parents, or
// where base is named with base as its one parent and the tree of
// base below the files (ADR-0007). No ref names it yet. The environment is the person's,
// for the agent that may hold the key. The program that signs is
// ssh-keygen, whatever the clone's configuration names.
func (r *Repository) WriteRoot(base string, files []File, author, keyFile string, environ []string) (string, error) {
	tmp, err := os.MkdirTemp("", "synapse-init")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }() // a temporary index
	index := "GIT_INDEX_FILE=" + filepath.Join(tmp, "index")
	run := func(args ...string) (string, error) {
		cmd := r.command(args...)
		cmd.Env = append(cmd.Env, index)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", &gitError{args: args, err: err, stderr: strings.TrimSpace(stderr.String())}
		}
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	if base != "" {
		if _, err := run("read-tree", base); err != nil {
			return "", err
		}
	}
	add, err := r.blobs(files)
	if err != nil {
		return "", err
	}
	if _, err := run(add...); err != nil {
		return "", err
	}
	tree, err := run("write-tree")
	if err != nil {
		return "", err
	}
	key, err := filepath.Abs(keyFile)
	if err != nil {
		return "", err
	}
	commit := []string{"-c", "gpg.format=ssh", "-c", "gpg.ssh.program=ssh-keygen", "-c", "user.signingKey=" + key, "-c", "i18n.commitEncoding=UTF-8", "commit-tree", "-S", "-F", "-"}
	if base != "" {
		commit = append(commit, "-p", base)
	}
	cmd := r.command(append(commit, tree)...)
	cmd.Env = append(cmd.Env, writer(author)...)
	for _, v := range environ {
		if strings.HasPrefix(v, "SSH_AUTH_SOCK=") || strings.HasPrefix(v, "HOME=") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Stdin = strings.NewReader("Found the line\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git did not sign the root: %w: %s\nWhere the key has a passphrase or lies in an agent, put it into the agent with ssh-add <private key file> and name the public file with --key", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// Found moves the branch to the root: it is made, or moved from the
// commit it had, which is the parent of the root. No other ref
// changes.
func (r *Repository) Found(ref, root, old string) error {
	steps := fmt.Sprintf("create %s %s\n", ref, root)
	if old != "" {
		steps = fmt.Sprintf("update %s %s %s\n", ref, root, old)
	}
	_, err := r.gitAs("synapse", []byte(steps), "update-ref", "-m", "synapse init", "--stdin")
	return err
}

// Unfinished names the commit that Git waits for, or returns an
// empty string: a merge, a cherry-pick, a revert, a git am or a
// rebase that is not finished. Its commit would stand on whatever the branch names then.
func (r *Repository) Unfinished() (string, error) {
	for _, open := range []struct{ file, what string }{
		{"MERGE_HEAD", "merge"}, {"CHERRY_PICK_HEAD", "cherry-pick"}, {"REVERT_HEAD", "revert"},
		{"rebase-apply", "git am or rebase"}, {"rebase-merge", "rebase"}, {"sequencer", "cherry-pick or revert of several commits"},
	} {
		file, err := r.gitAs("synapse", nil, "rev-parse", "--path-format=absolute", "--git-path", open.file)
		if err != nil {
			return "", err
		}
		if _, err := os.Lstat(file); err == nil {
			return open.what, nil
		}
	}
	return "", nil
}

// Blocked says what keeps the files from being written into the
// working tree and named to the index, or returns an empty string: a
// file that is there already or that the index holds, something that
// is no directory where a directory goes, or an index that another
// program holds.
func (r *Repository) Blocked(top string, files []File) (string, error) {
	for _, f := range files {
		staged, err := r.git(nil, "ls-files", "--stage", "-z", "--", ":(literal,top)"+f.Path)
		if err != nil {
			return "", err
		}
		if len(staged) > 0 {
			return fmt.Sprintf("the index holds %s already, staged and not committed", f.Path), nil
		}
		name := filepath.Join(top, filepath.FromSlash(f.Path))
		if _, err := os.Lstat(name); err == nil {
			return fmt.Sprintf("the working tree holds %s already", f.Path), nil
		}
		for dir := filepath.Dir(name); dir != top && len(dir) > len(top); dir = filepath.Dir(dir) {
			info, err := os.Lstat(dir)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", err
			}
			if !info.IsDir() {
				return fmt.Sprintf("%s in the working tree is no directory", dir[len(top)+1:]), nil
			}
		}
	}
	index, err := r.gitAs("synapse", nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(index + ".lock"); err == nil {
		return "another program holds the index of the repository (" + index + ".lock)", nil
	}
	return "", nil
}

// PutFiles writes the files into the working tree, none of which is
// there yet, and names them to the index. Where it fails, it takes
// back what it wrote.
func (r *Repository) PutFiles(top string, files []File) error {
	for i, f := range files {
		if err := putFile(filepath.Join(top, filepath.FromSlash(f.Path)), f.Content); err != nil {
			r.TakeBack(top, files[:i])
			return err
		}
	}
	add, err := r.blobs(files)
	if err == nil {
		_, err = r.git(nil, add...)
	}
	if err != nil {
		r.TakeBack(top, files)
	}
	return err
}

// putFile writes a file that is not there yet. A file that it could
// not write whole is removed again.
func putFile(name string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	//nolint:gosec // G304, G302: a file of the configuration in the working tree, readable as the others.
	out, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = out.Write(content)
	if closing := out.Close(); err == nil {
		err = closing
	}
	if err != nil {
		_ = os.Remove(name) // the file is this run's own
	}
	return err
}

// TakeBack removes files that PutFiles wrote from the working tree
// and from the index, and the directories that are empty then. It is
// the way back of a founding that failed, and it does what it can:
// whatever stays is named by the next run.
func (r *Repository) TakeBack(top string, files []File) {
	if len(files) == 0 {
		return
	}
	drop := []string{"update-index", "--force-remove", "--"}
	for _, f := range files {
		name := filepath.Join(top, filepath.FromSlash(f.Path))
		_ = os.Remove(name)
		// A directory that holds something else stays.
		for dir := filepath.Dir(name); dir != top && len(dir) > len(top); dir = filepath.Dir(dir) {
			if os.Remove(dir) != nil {
				break
			}
		}
		drop = append(drop, f.Path)
	}
	_, _ = r.git(nil, drop...)
}

// NoDirectory names what the tree of a commit holds at a path where
// that is no directory: a file, a symbolic link or a submodule. It
// returns an empty string for a directory and for nothing.
func (r *Repository) NoDirectory(commit, path string) (string, error) {
	out, err := r.git(nil, "ls-tree", "-z", commit, "--", path)
	if err != nil {
		return "", err
	}
	entry, _, _ := strings.Cut(string(out), "\t")
	switch fields := strings.Fields(entry); {
	case len(fields) != 3 || fields[1] == "tree":
		return "", nil
	case fields[1] == "commit":
		return "a submodule", nil
	case fields[0] == "120000":
		return "a symbolic link", nil
	}
	return "a file", nil
}

// Holds says whether the tree of a commit holds a path.
func (r *Repository) Holds(commit, path string) bool {
	_, err := r.git(nil, "cat-file", "-e", commit+":"+path)
	return err == nil
}

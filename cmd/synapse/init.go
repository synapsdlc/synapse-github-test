package main

import (
	"errors"
	"flag"
	"io"
	"path"
	"strings"

	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/adapter/podman"
	"javafreedom.org/synapsdlc/internal/adapter/srt"
	"javafreedom.org/synapsdlc/internal/adapter/sshkeygen"
	"javafreedom.org/synapsdlc/internal/core"
)

const initUsage = `
init:

  synapse init [options] -- <check> [argument...]

Founds the line of a project (PDR-0005): writes the rule file and the
signers with you as the first person, and the root that holds them,
signed with your key. The check is the program that says whether a
change is fit to merge, such as make check; it runs in a sandbox,
srt where none is named. For srt the root also holds the settings
.synapse/sandbox.json: the check reads and writes the merge result,
reads nothing of your home directory and reaches no network. Prints
the id of the root. In a repository with a history the
root is a commit on the branch you are on: no commit changes, and
what lies below the root is not judged.

  -C <dir>                found in the repository in <dir>
  --principal <principal> who you are in the signers, such as your
                          e-mail address
  --key <key file>        your SSH key, private or public; name a second
                          key as a backup with a second --key
  --role <role>           the role you hold and every path needs,
                          maintainer where not named
  --sandbox <srt|podman>  the sandbox the check runs in, srt where
                          not named
  --image <image>         with --sandbox podman: the image of the
                          container, best named by its digest
  --no-sandbox            write the check as it is, without a sandbox

Exit status: 0 the line is founded, 1 nothing is founded, also where
the line is founded already, 2 the command could not run or verify
would give no verdict on the branch.
`

// sandbox is the port for the program that the check of a new line
// runs in.
type sandbox interface {
	// Name is what a person installs.
	Name() string
	// Installed says whether it stands in the path of the environment.
	Installed(environ []string) bool
	// Command returns the check as it runs in the sandbox.
	Command(check []string) []string
	// Install is the command that installs it, or empty.
	Install() string
	// Settings returns the file that holds the limits of the sandbox,
	// by its path in the project, and what a new line writes there;
	// an empty path where the sandbox reads no such file.
	Settings() (path string, content []byte)
}

// list collects an option that may be named several times.
type list []string

func (l *list) String() string     { return strings.Join(*l, " ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

// found founds a line for the person at the session.
func (s *session) found(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("C", ".", "")
	principal := flags.String("principal", "", "")
	var keys list
	flags.Var(&keys, "key", "")
	role := flags.String("role", "maintainer", "")
	bare := flags.Bool("no-sandbox", false, "")
	sandboxName := flags.String("sandbox", "", "")
	image := flags.String("image", "", "")
	named := map[string]bool{}
	switch err := flags.Parse(args); {
	case err != nil:
		return s.wrongUse("init", "%v", err)
	case *principal == "":
		return s.wrongUse("init", "--principal is missing")
	case len(keys) == 0:
		return s.wrongUse("init", "--key is missing")
	case flags.NArg() == 0:
		return s.wrongUse("init", "no check is named")
	case flags.Arg(0) == "":
		return s.wrongUse("init", "the check names no program")
	}
	flags.Visit(func(f *flag.Flag) { named[f.Name] = true })
	var in sandbox = srt.Sandbox{}
	switch {
	case *bare && (named["sandbox"] || named["image"]):
		return s.wrongUse("init", "--no-sandbox names no sandbox, and --sandbox <srt|podman> or --image names one")
	case named["sandbox"] && *sandboxName != "srt" && *sandboxName != "podman":
		return s.wrongUse("init", "the sandbox is named with --sandbox <srt|podman>, not %q", *sandboxName)
	case *sandboxName == "podman" && (*image == "" || strings.HasPrefix(*image, "-")):
		return s.wrongUse("init", "--sandbox <srt|podman>: podman needs the image of the container, named with --image <image>, and %q is none", *image)
	case *sandboxName == "podman" && !(podman.Sandbox{Image: *image}).Named():
		return s.wrongUse("init", "--image: %q is no name of an image, such as docker.io/library/golang@sha256:<digest>", *image)
	case *sandboxName == "podman":
		in = podman.Sandbox{Image: *image}
	case named["image"]:
		return s.wrongUse("init", "--image names the image for --sandbox <srt|podman> with podman; srt takes none")
	}
	f := &founding{session: s, keyFiles: keys, bare: *bare, sandbox: in}
	f.Founding = core.Founding{Principal: *principal, Role: *role, Check: flags.Args()}
	status, err := f.run(*dir)
	if err != nil {
		say(s.stderr, "synapse init: %v\n", err)
		return exitError
	}
	return status
}

// founding is one run of init.
type founding struct {
	*session
	core.Founding
	keyFiles []string
	bare     bool
	sandbox  sandbox
}

// refuse says why nothing is founded.
func (f *founding) refuse(format string, args ...any) (int, error) {
	say(f.stderr, "nothing is founded: "+format+"\n", args...)
	return exitInvalid, nil
}

func (f *founding) run(dir string) (int, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return 0, err
	}
	defer repo.Close()
	for _, file := range f.keyFiles {
		key, err := sshkeygen.Signer{KeyFile: file}.PublicKey()
		if err != nil {
			return 0, err
		}
		f.Keys = append(f.Keys, key)
	}
	if !f.bare {
		if !f.sandbox.Installed(f.environ) {
			other := "--sandbox podman --image <image>"
			if f.sandbox.Name() != (srt.Sandbox{}).Name() {
				other = "--sandbox srt"
			}
			install := "install it"
			if how := f.sandbox.Install(); how != "" {
				install += " with " + how
			}
			return f.refuse("the check runs in the sandbox %s, which is not installed; %s, or choose the other sandbox with %s, or a check without a sandbox with --no-sandbox", f.sandbox.Name(), install, other)
		}
		if _, container := f.sandbox.(podman.Sandbox); container {
			for _, word := range f.Check {
				if core.BelowConfiguration(word) {
					return f.refuse("the word %q of the check names a file below %s. approve gives the check such a file as the target holds it, at a place outside the merge result, and the container of podman holds the merge result alone: the check would never run. Keep the file elsewhere in the tree, or choose --sandbox srt", word, core.ConfigurationDir)
				}
			}
		}
		f.Check = f.sandbox.Command(f.Check)
	}
	var refusal *core.Refusal
	if _, err := f.Configuration(); errors.As(err, &refusal) {
		return f.refuse("%s: %s", refusal.Rule, refusal.Text)
	} else if err != nil {
		return 0, err
	}
	files := []git.File{{Path: core.SignersPath, Content: f.Signers()}, {Path: core.RuleFilePath, Content: f.RuleFile()}}
	// The settings of the sandbox are written where the project has
	// none; settings that the branch holds stay as they are.
	settings, keeps := "", false
	if !f.bare {
		var content []byte
		if settings, content = f.sandbox.Settings(); settings != "" {
			files = append(files, git.File{Path: settings, Content: content})
		}
	}

	// Where the root goes: the branch HEAD names, above nothing or
	// on a history that holds no configuration yet.
	ref, old, err := repo.Head()
	if err != nil {
		return 0, err
	}
	if !strings.HasPrefix(ref, "refs/heads/") {
		return f.refuse("HEAD names no branch; switch to the branch that holds the files to found on")
	}
	if what, err := repo.Unfinished(); err != nil {
		return 0, err
	} else if what != "" {
		return f.refuse("a %s is not finished, and its commit would stand on the root with no approval; finish it or give it up, and found the line then", what)
	}
	top, err := repo.TopLevel()
	if err != nil {
		return 0, err
	}
	if old != "" {
		if why, err := repo.Refused(); err != nil {
			return 0, err
		} else if why != "" {
			return f.refuse("%s, and verify judges no such repository", why)
		}
		// The lowest commit whose configuration is accepted is the
		// root, so the whole line is read, as the judge reads it.
		root, err := core.RootOf(repo, verifier, old)
		if err != nil {
			return 0, err
		}
		if root != "" {
			return f.refuse("the branch holds a configuration already (in the commit %s, which is the root of its line); a line is founded once", root)
		}
		// The two files go into a directory; Git would refuse them
		// beside a file of its name, in its own words.
		if what, err := repo.NoDirectory(old, path.Dir(core.RuleFilePath)); err != nil {
			return 0, err
		} else if what != "" {
			return f.refuse("the branch holds %s as %s, and the configuration goes into a directory of that name; remove it in a commit, and found the line above that commit", path.Dir(core.RuleFilePath), what)
		}
		if repo.Holds(old, core.RuleFilePath) {
			return f.refuse("the branch holds a rule file that is not accepted (%s); remove it and what is left of its signers in a commit, and found the line above that commit", core.RuleFilePath)
		}
		if repo.Holds(old, core.SignersPath) {
			return f.refuse("the branch holds signers and no rule file (%s), left by an earlier attempt; remove them in a commit, and found the line above that commit", core.SignersPath)
		}
		if settings != "" && repo.Holds(old, settings) {
			what, err := repo.NoDirectory(old, settings)
			if err != nil {
				return 0, err
			}
			if what != "a file" {
				if what == "" {
					what = "a directory"
				}
				return f.refuse("the branch holds %s as %s, and the check reads the settings of its sandbox from a file of that name; remove it in a commit, and found the line above that commit", settings, what)
			}
			files, keeps = files[:len(files)-1], true
		}
	}
	if why, err := repo.Blocked(top, files); err != nil {
		return 0, err
	} else if why != "" {
		return f.refuse("%s", why)
	}

	root, err := repo.WriteRoot(old, files, f.Principal, f.keyFiles[0], f.environ)
	if err != nil {
		return 0, err
	}
	reasons, err := core.Founds(repo, verifier, root)
	if err != nil {
		return 0, err
	}
	if len(reasons) > 0 {
		for _, reason := range reasons {
			say(f.stderr, "nothing is founded: %s: %s\n", reason.Rule, reason.Text)
		}
		return exitInvalid, nil
	}
	// The files stand in the working tree and the index before the
	// branch moves: a run that ends between the two leaves two new
	// files, which the next run names, and no deletion that a commit
	// would carry into the line.
	if err := repo.PutFiles(top, files); err != nil {
		return 0, err
	}
	if err := repo.Found(ref, root, old); err != nil {
		repo.TakeBack(top, files)
		return 0, err
	}
	say(f.stdout, "%s\n", root)
	branch := strings.TrimPrefix(ref, "refs/heads/")
	// A clone keeps one root. Where it keeps another, verify refuses
	// this line unless its root is named.
	if kept, err := repo.Kept(ref); err == nil && len(kept.Roots) > 0 && (len(kept.Roots) != 1 || kept.Roots[0] != root) {
		say(f.stderr, "The line of %s is founded on this root. Write its id where people find it,\nsuch as the README. This clone keeps another root, %s, and a clone keeps one:\njudge this line with synapse verify --root %s %s\n", branch, strings.Join(kept.Roots, " "), root, ref)
	} else {
		say(f.stderr, "The line of %s is founded on this root. Write its id where people find it,\nsuch as the README, and keep it in this clone: synapse verify %s\n", branch, ref)
	}
	if old != "" {
		say(f.stderr, "The root is a commit on %s: the history below it is not judged, and no commit changed.\n", old)
	}
	switch {
	case f.bare:
		say(f.stderr, "The check runs without a sandbox, as you chose: %s\n", strings.Join(f.Check, " "))
	case keeps:
		say(f.stderr, "The branch holds %s already: the root keeps it, and the check runs with those settings.\n", settings)
	case f.sandbox.Name() == "podman":
		in := f.sandbox.(podman.Sandbox) //nolint:forcetypeassert // podman is the one sandbox of that name.
		say(f.stderr, "The check runs in a container of podman without network. An image that a machine lacks fails the check:\nwhoever approves loads it first with podman pull %s\n", in.Image)
		if !in.Pinned() {
			say(f.stderr, "The image names no digest: its tag names whatever a machine holds under it. Pin it as <name>@sha256:<digest>,\nwhich podman image inspect --format '{{.Digest}}' %s prints, in a change of the rule file.\n", in.Image)
		}
	case settings != "":
		say(f.stderr, "The check runs in the sandbox %s with the settings %s: it reads and writes the merge result,\nreads nothing of your home directory and reaches no network. A change of that file widens it.\n", f.sandbox.Name(), settings)
	}
	return exitValid, nil
}

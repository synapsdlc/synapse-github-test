# `synapse init`

`synapse init` founds the line of a project (PDR-0005, T1): it writes
the configuration with you as the first person, and the root that
holds it.

```
synapse init [options] -- <check> [argument...]
```

The check is the program that says whether a change is fit to merge,
with its arguments, such as `make check`. No shell reads it. The
`--` may be left out: the check starts at the first word that is no
option of `init`. It is needed where the program of the check
itself starts with `-`.

| Option | What it does |
|---|---|
| `-C <dir>` | founds in the repository in `<dir>` |
| `--principal <principal>` | who you are in the signers; choose a name that stays, such as an e-mail address (P7) |
| `--key <key file>` | your SSH key, the private file or the public one; a second `--key` names a backup key (T4) |
| `--role <role>` | the role you hold and every path needs; `maintainer` where not named |
| `--sandbox <srt\|podman>` | the sandbox the check is written into; `srt` where not named |
| `--image <image>` | the image of the container, with `--sandbox podman` and only there |
| `--no-sandbox` | writes the check as it is, without a sandbox |

## What it writes

- `.synapse/allowed_signers`: one line per key, with your principal
  and the option `namespaces="git,synapse-approval"`.
- `.synapse/rules.toml`: the check, your role with you as its one
  holder, and that role as `default`, so every path needs it.
- `.synapse/sandbox.json`, where the check runs in `srt`: the
  settings of the sandbox ("The check and its sandbox").
- The root: a commit that holds these files, signed with Git by
  your first key. In an empty repository it has no parent, above a
  history it has the head of your branch as its one parent. Git asks for the passphrase or
  the touch.

It prints the id of the root, and nothing else, to its output. Write
the id where people find it, such as the README, and keep it in your
clone with `synapse verify refs/heads/<branch>`; `init` keeps nothing
itself (L7).

Verify the signature of the root with the signers it holds:

```
git -c gpg.format=ssh -c gpg.ssh.allowedSignersFile=.synapse/allowed_signers verify-commit main
```

## The check and its sandbox

The check of a branch is code of that branch on the approver's
machine (`docs/threat-model.md`). So `init` writes it into the
sandbox `srt`: `-- make check` becomes
`check = ["srt", "--settings", ".synapse/sandbox.json", "--", "make", "check"]`.
Where the sandbox is not installed, `init` founds nothing and names
the other ways. `--no-sandbox` writes the bare command; `init` then
names it as your choice.

Without settings `srt` lets a check write nowhere, not even into the
merge result, so `init` writes them into the root:

```json
{
  "filesystem": {
    "denyRead": ["~"],
    "allowRead": [".", "../target"],
    "allowWrite": ["."],
    "denyWrite": []
  },
  "network": {
    "allowedDomains": [],
    "deniedDomains": []
  }
}
```

The check starts in the merge result, so `.` is that directory: the
check reads and writes it, reads nothing else below your home
directory, writes nowhere else and reaches no network. A write to
another place fails with `Read-only file system`, also to `/tmp`;
below the home directory, which the check sees empty, it is lost
when the check ends. The limits are the same for everyone who
approves. Tried with `srt` 0.0.83 on Linux.

`../target` is the directory beside the merge result where `approve`
writes a file that a word of the check takes from the target
(`docs/approve.md`). It lies below your cache, which the home
directory mostly holds, so without that entry such a check never
runs: its file is not there for it. The check reads the directory
and cannot write it. Run by hand in your working tree, the same
settings let the check read a directory `target` beside the
repository, where one lies.

- **The settings are a security path.** `approve` gives the check
  the file as the target holds it, never as the branch brings it
  (`docs/approve.md`), and with the one role of a new line every
  path needs that role. Once the rule file has rules for paths,
  give `.synapse/sandbox.json` a rule that keeps the role on it, as
  this repository does.
- **Widen them in a change of their own.** A check that needs a
  tool from outside the tree, such as a linter below `~/.cache`,
  gets that path in `allowRead`, and settings of your own that
  hide the home directory keep `../target` there; a check that
  writes temporary
  files gets a directory below the tree, named to it by `TMPDIR`,
  as the `Makefile` of this repository does. Paths are read from
  the directory the check starts in; `~` is the home directory.
  The change that widens the settings is checked with the settings
  of the target, so it comes before the change that needs it.
- **A project that holds `.synapse/sandbox.json` already keeps
  it.** `init` writes the check with it and says so.

`--sandbox podman --image <image>` writes the check into a container
instead:

```
synapse init --principal you@example.org --key ~/.ssh/id_approval.pub \
  --sandbox podman --image docker.io/library/golang@sha256:<digest> -- make check
```

The check becomes `podman run --rm --pull=never --network=none
--userns=keep-id --volume .:/work --workdir /work <image> make
check`. The container
reaches no network, is removed afterwards and runs as you. It sees
the image and the merge result, which is mounted for writing at
`/work`, and nothing else of your machine. So the image holds
everything the check needs, such as the modules a build would load.

- **The image is the project's to name**, and it is part of the
  rule file: a change of it is approved by every role (P4). Name it
  by its digest. A tag names whatever a machine holds under it, and
  `init` says so where the image names no digest. `init` refuses a
  name that has not the form of a name of an image, such as one
  with a blank, as a wrong use. It refuses a transport of podman
  as well, such as `oci-archive:image.tar` or `dir:image`: the
  image would be a file of the tree, which a branch changes under
  the role of that path alone, and podman would keep it under
  whatever name the file states.
- **Nothing is loaded while a person approves.** An image that the
  machine lacks fails the check (`--pull=never`); whoever approves
  loads it first with `podman pull <image>`, and `init` names that
  command.
- **No word of the check lies below `.synapse`.** `approve` gives
  the check such a file as the target holds it, at a place outside
  the merge result, and the container holds the merge result alone:
  the check would never run. `init` founds nothing then, in every
  spelling of the word, such as `./.synapse/check.sh` or
  `--file=.synapse/check.mk`. Keep the file elsewhere in the tree,
  or choose `srt`.
- **The limits stand in the check**, where `srt` reads them from
  its settings file.
- **Not tried:** a host with SELinux, where the tree that is
  mounted into the container needs a label, and podman on macOS,
  which runs the container in a virtual machine
  (`docs/troubleshooting.md`).
- `--sandbox srt` is what `init` does where no sandbox is named.
  `--image` belongs to podman alone, and `--no-sandbox` goes with
  neither.

## In an empty repository

The root holds the configuration, with the settings of `srt`, and
nothing else. They stand in the
working tree and in the index afterwards. Files you have there
already stay untouched and uncommitted; they reach the line as a
first change.

## In a repository with a history

Run `init` on the branch to protect. The root is one commit on the
head of that branch: it holds the files of the head and the
configuration. No commit changes its id, and no ref moves but the
branch (ADR-0007). What you have not committed stays as it is.

What lies below the root is not judged: `verify` counts those commits
and answers "below the root" for one of them. Open branches that were
cut before the root merge without a rebase (`docs/founding.md`,
section 4).

A line has one root, the lowest commit with a configuration that the
rules accept. An earlier attempt whose rule file the rules refuse is
history and does not stop `init`, once the head no longer holds that
file. To found a new line beside the history instead, make an orphan
branch with Git first and run `init` there.

A clone keeps one root for all its targets. A project that adopts
`synapse` on a second branch that was cut before the first root has
a second root; `verify` judges that target with `--root` and keeps
no head for it (`docs/verify.md`).

## Founded with the wrong check, principal or key

The configuration of the root changes like every file: by a change
that is approved under it.

- A wrong check stands in the way of its own correction, since
  `approve` runs the check of the target on the merge result. Bring
  one change that corrects `check` in `.synapse/rules.toml` and also
  makes the old check pass on its result, such as a `Makefile` with
  the target it names.
- Where nobody has cloned the line yet, found it again instead: take
  the root off the branch (`git reset --hard HEAD~1` where the root
  has a parent; in a new repository remove the repository), remove
  `.synapse` from the working tree, and drop what the clone keeps of
  the old root before `init` runs again:

  ```
  git config --local --unset synapse.root
  git config --local --unset synapse.refs/heads/main.head
  ```

A configuration that the rules accept and that was committed by hand
is the root as well. Removing it in a later commit does not withdraw
it: the line is founded once.

## What it refuses

It founds nothing and ends with the status 1 where

- the principal, the role or a key is none the rules take (P5, P7),
  or one key is named twice;
- the sandbox is not installed and `--no-sandbox` is not named;
- the line of the branch has a root already, at its head or below
  it: a line is founded once;
- the head of the branch holds a rule file that the rules refuse, or
  signers: remove them in a commit first;
- the head of the branch holds `.synapse` as a file, a symbolic link
  or a submodule, where the configuration needs a directory: remove
  it in a commit first;
- the repository is one that `verify` judges none of, such as a
  shallow clone (L6);
- `HEAD` names no branch: it is detached, or it names another ref,
  such as a tag;
- a merge, a cherry-pick, a revert, a `git am` or a rebase is not
  finished: its commit would stand on the root with no approval;
- the head of the branch holds `.synapse/sandbox.json` as a
  directory, a symbolic link or a submodule, where the check runs
  in `srt`;
- the working tree holds one of the files already, or the index
  holds one that you staged, or `.synapse` in the working tree is a
  file or a symbolic link and no directory, or another program holds
  the index;
- the files of the branch are such that no root may hold them (L2,
  P8), such as two names that differ only in case.

Status 2 says that the command could not run: wrong use, no
repository, a key file that cannot be read or that holds a key of a
type that signs no approval, such as RSA, a signature that Git did
not make; also a line on which `verify` would give no verdict, such
as one with a rule file of a format that this `synapse` does not
know. No hook of the clone runs, and no program that the clone's
configuration names: `ssh-keygen` signs the root, and nothing
watches the working tree.

All of this is found before a ref moves. `init` writes its files
into the working tree and the index first and moves the branch
last. Where a file cannot be written or the branch cannot be moved,
nothing is founded: `init` takes back what it wrote and ends with
the status 2. A run that is killed between the two steps leaves
files of the root, new in the working tree and staged, and the branch where
it was; the next run names them and founds nothing. Remove them with
`git rm -r -f .synapse` and run `init` again.

## The choices and their answers

Each was a proposal of the agent that built `init`; the maintainer's
answer stands at the marker.

<!-- answered: maintainer, 2026-12-29 -->
- **Without `srt`, `init` refuses** and does not fall back to the
  bare command. Answer: it stays so until a second sandbox, such as
  podman, can be chosen. Since 1.3.0 podman can be chosen, and
  `init` still refuses where the named sandbox is not installed: it
  names the other one and `--no-sandbox`. The sandbox of `init` stands behind a port,
  so that a second one is a new adapter (ADR-0006). PDR-0005 says "srt where it is installed"; a silent
  fallback would make the weaker check the default on such a machine.

<!-- answered: maintainer, 2026-12-30 -->
- **`init` writes the settings of `srt`.** Answer: as proposed,
  `.synapse/sandbox.json` with the merge result open and nothing
  else, and the check with `--settings`. On 2026-12-29 the answer
  had been a check without a settings file, since which paths a
  check may read and write is the project's to say. The release
  review of 1.3.0 showed what that cost: without settings no check
  can write anything, and the first real check of a project failed.
  The project still says it, by a change of the file.

<!-- answered: maintainer, 2026-12-29 -->
- **One person, one role, no rule.** Answer: it stays so. More people, more roles and
  rules for paths come as changes above the root, or with a founding
  by hand.

<!-- answered: maintainer, 2026-12-29 -->
- **The author and the committer of the root are the principal**, as
  for an approval (`docs/approve.md`), and its message is `Found the
  line`. Answer: it stays so, with the answer for an approval.

<!-- answered: maintainer, 2026-12-29 -->
- **`go install javafreedom.org/synapsdlc/cmd/synapse@latest`** in
  the quickstart needed the module path served. The test of the
  quickstart builds the program from the tree and runs no line that
  installs. Answer: the maintainer serves the module path; where it is
  not served when 1.0.0 is tagged, the release change puts the build
  from a clone in the place of that line. It was not served, and
  the change after the release did so (2026-12-29).

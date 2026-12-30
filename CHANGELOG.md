# Changes

What a release changes for whoever uses `synapse`. The rules of the
guarantee are `docs/rules.md`; a release that changes them says so.

## 1.4.0

No rule of the guarantee changes: a line has the same root and the
same verdicts as in 1.3.0, and a line founded by one is read the
same by the other. One change of `approve` and `check` can stop a
check that 1.3.0 ran; it is the first point.

- **Look at your rule file before you update.** A word of the check
  is read as a path: every spelling that leads below `.synapse/`,
  such as `./.synapse/limits`, and the path after the first `=` of
  a word, such as `--limits=.synapse/limits`, name the file as the
  target holds it; 1.3.0 took only a word that begins with
  `.synapse/`. Such a word that names no regular file of the
  target stops every check, also the check of the change that
  would mend it, and a pattern such as `--exclude=.synapse/*` is
  such a word. Change it with 1.3.0 first. A word that names the
  directory `.synapse` or a directory below it hands the check
  that directory as the target holds it; up to 1.3.0 a directory
  below `.synapse` stopped the check, and `.synapse` itself was
  the directory of the merge result (`docs/approve.md`).
- `approve --yes` shows what a run shows, runs the check and signs
  without the question. It reads nothing from its input; every
  refusal and every exit status stays, and `verify` cannot tell
  such an approval from a typed one. With `--check-only` it is a
  wrong use (`docs/approve.md`, `docs/keys.md`).
- `init` writes `.synapse/sandbox.json` into the root where the
  check runs in `srt`, and the check as `srt --settings
  .synapse/sandbox.json -- <check>`: the check reads and writes the
  merge result, reads nothing else of the home directory and
  reaches no network. Before, such a check could write nowhere. A
  project that holds the file keeps it; a line that is founded
  already does not change (`docs/init.md`).
- `init --sandbox podman` refuses an image whose name has not the
  form of a name of an image or names a transport, writes the check
  with `--pull=never`, and refuses a word of the check below
  `.synapse`, which the container would never see. `init` founds
  nothing while a `git am`, a rebase or a sequence of cherry-picks
  is open, and ends with the status 0 after it founded where nobody
  reads its output.
- `check --tree <id>` names the tree that a merge commit is to hold
  and refuses where it is not the tree of the presumed merge (M3);
  the JSON of `check` has the new field `tree`.
  `contrib/pre-merge-commit` uses it, so the hook refuses a merge
  with `-s ours` before Git commits it. Install the hook again
  (`docs/check.md`).
- `check` and `approve` note an approval that lies below a tip
  which nobody approved (W1): the line `note`, and the field `note`
  of the JSON. The note refuses nothing.
- `verify` names the last valid head below an invalid line, and
  above a commit that is no merge how what stands there is kept and
  the line is set back. The JSON does not change.
- Refusals name the next step: the full ref of a branch that only a
  remote holds and the command that makes it, `--target` for a
  target of a remote, the command that removes a kept head, the
  branch of the change where `approve` was given the target. A
  check that failed with a file of the target says so in its last
  line.
- A contribution from a fork has its pages: `CONTRIBUTING.md` for
  both sides, `docs/forge.md` for what was tried on a Forgejo with
  `scripts/try-fork.sh`. `docs/keys.md` has the steps that add a
  second person, and `docs/troubleshooting.md` what is known to
  differ on macOS.
- Three small programs around the core are named in `README.md`:
  `synapse-codeowners`, `synapse-export` and `synapse-fresh`, in
  the repository `synapsdlc-tools`, with versions of their own.
  None of them judges.

## 1.3.0

No rule of the guarantee changes: a line has the same root and the
same verdicts as in 1.2.0.

- `init --sandbox podman --image <image>` writes the check into a
  container of podman without network, as a second sandbox beside
  `srt`, which stays where none is named. A sandbox that is not
  installed founds nothing, and `init` names both other ways
  (`docs/init.md`).
- `contrib/pre-merge-commit` is a hook for Git that runs `check`
  before a merge commit is made and refuses the merge where `check`
  does not find it valid. It is a comfort and no part of the
  guarantee (`docs/check.md`).
- `check` names a tip that claims to be an approval and is none as
  the line `note` and in the new field `note` of the JSON. It left
  `refused`: a caller that read `refused` to find such a tip reads
  `note` now. `refused` holds only what makes the merge invalid
  whoever approves.
- `init` writes its two files into the working tree and the index
  before it moves the branch, and takes them back where the founding
  fails. A run that is killed leaves one or two new files and no
  staged deletion. Where the files cannot be written, nothing is founded
  and the status is 2; before, the line was founded and the run
  named the command that brings the files.
- The walk below the root keeps no commit message and reads a top
  tree that many commits hold once: 100 000 commits below the root
  with messages of 3000 bytes took 732 MB and take 138 MB
  (`docs/verify.md`).
- The line `below` of the report of `verify` has another text: it
  read `below  <n> commits of the line, not judged` and reads
  `below  the root: <n> commits of the line, the history from
  before it, not judged`. A caller that reads the text and not the
  JSON reads the new one.
- A wrong use repeats its reason after the usage. `approve` speaks
  of a push only in a clone with a remote. `init` says what the head
  holds at `.synapse` where that is no directory, and names
  `verify --root` where the clone keeps another root. `check` names
  no root on a line without one and says why the line has none, and
  the line `needs` reads `no role` where a change needs none. The
  JSON of `check` has no `root` on such a line.
- The documents name the platforms: Linux tried, macOS supported and
  not tried, Windows through WSL (`README.md`).

## 1.2.0

This changes what counts as a valid approval: which commit is the
root (L1, L2, L5, L6, L7, M1, P5, T3 of `docs/rules.md`,
ADR-0007). A line that 1.1.0 found valid has the same root and the
same verdicts.

- A project with a history adopts `synapse` without a cut. The root
  is the lowest commit of the line whose configuration is accepted,
  and it may have one parent. The commits below it are not judged;
  `verify` counts them in the new line `below` of the report (`below`
  in the JSON).
- `init` in a repository with a history writes the root as one commit
  on the branch. No other ref moves, and the option `--earlier` is
  gone: a script that names it fails with the status 2.
- `verify --commit` and `--tag` answer `below the root` for a commit
  below the root, with the exit status 5.
- A commit below the root with a rule file that the rules refuse is
  history; a note of the report names it. A line on which no commit
  holds an accepted configuration is invalid as before, and the
  reason now says that the line has no root.
- A rule file whose first line states a format above `synapse = 1`
  ends `verify`, `check`, `approve` and `init` with the status 2 and
  the word that a newer `synapse` is needed.
- An approval whose `Target` lies below the root does not count (M1).
- A refusal by `--root` or the kept root says whether the other
  commit lies above or below the root of the line, or the target is
  behind. A line that does not hold that root at all is refused
  without a search for its own root, and the report then names none.
- A release before this one calls a line with such a root invalid,
  never valid.
- Every run of `verify`, `check`, `approve` and `init` reads the
  whole history below the root: about ten seconds and 200 MB for
  100 000 commits (`docs/verify.md`). A line whose root has no
  parents costs what it did.
- `init` refuses three more states and founds nothing: `HEAD` names
  a ref that is no branch, such as a tag; a file of the configuration
  is staged in the index; a merge, a cherry-pick or a revert is not
  finished. It founded in all three.
- `init` signs the root with `ssh-keygen` and runs no program that
  the clone's configuration names. It ran the clone's
  `gpg.ssh.program` and `core.fsmonitor`.
- The presumed merge of `check` and `approve` names no encoding of
  the clone (`i18n.commitEncoding`).
- `check` and `approve` say that the target is behind the root where
  it was set back below it, as `verify` does. They said that the
  line stands on another root.

## 1.1.0

None of these changes what counts as a valid approval. One changes
what `verify` says of a commit: an id in upper case, below.

- `synapse approve --check-only <branch>` runs the check of an
  approval without a key and signs nothing.
- `approve` and `check` make the presumed merge from the objects
  alone: a merge driver that the clone names no longer runs there.
- `verify --tag` gives no verdict for a tag that states another type
  than its object has.
- A wrong use names its reason before the usage. `check` answers
  `refused`, also in the JSON, where the line is refused and no merge
  was judged; the exit status is as before.
- `approve` shows the words of the check quoted and names a submodule
  as one. Its hint for the merge names the branch as
  `'refs/heads/<branch>'`.
- `check` names a symbolic link and a submodule among the paths; the
  JSON has the new field `kinds`.
- A run of `approve` removes the directories that earlier runs of the
  same clone left when they were killed.
- A commit of the line that names its tree or a parent in upper case
  is invalid (L6) and can be repaired; `verify` ended without a
  verdict there. So it did for a rule file whose entry names a tree,
  which now is a refused configuration (P5).
- `verify --tag` gives no verdict for a tag without the line of its
  name, which Git refuses.
- The removal of a directory of the check follows no link out of it.
- `synapse help` and `synapse version`, also as `--help` and
  `--version`.
- The published jobs name the image of Go by its digest.

## 1.0.0, 2026-12-29

The first release: `verify`, `approve`, `init` and `check`, the CI
job that judges and the guide to the forge.

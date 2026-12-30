# Troubleshooting

What `synapse` says when it refuses, and what to do. A reason names
a rule of `docs/rules.md` by its number.

## `approve`

- **`T3: no root is named and the clone keeps none`.** A fresh clone
  keeps no root. Run `synapse verify refs/heads/main` once and
  compare the root it names with the published id, or name the id
  to `approve` itself with `--root`. A `verify --root` keeps nothing
  in a fresh clone, so it does not help here.
- **`the repository holds no branch ...`.** `approve` takes a local
  branch. In a fresh clone make it first:
  `git branch <branch> origin/<branch>`. Where a remote holds a
  branch of the name, the run names its full ref and this command;
  `check` judges the full ref as it is. Where the clone has no
  branch of the target, such as one made with `--single-branch` of
  another branch, both name `--target refs/remotes/origin/main`.
- **`M3: the branch ... is the target itself`.** `approve` is given
  the branch of the change, never the target: name the branch
  that is to be merged.
- **`note W1: the commit ... below the tip is an approval`.** A
  commit was added after somebody approved. The approval counts for
  the commit it names alone; approve the new tip. An approval there
  that names another commit is not noted.
- **The check ends with `No such file or directory` for a file
  below `.../synapse/check/.../target/`.** The settings of the
  sandbox hide the home directory, and with it the place where
  `approve` writes the files of the target. Add `"../target"` to
  `allowRead` in `.synapse/sandbox.json`. Until that change is
  merged every check fails the same way, also its own: approve it
  once with `XDG_CACHE_HOME` set to a directory outside your home
  directory.
- **The signing fails**, with `incorrect passphrase` or
  `ssh_askpass: ... No such file or directory`. OpenSSH could not ask
  for the passphrase. Put the key into the agent with `ssh-add` and
  name the public file: `--key ~/.ssh/id_approval.pub`. Nothing was
  approved; do not merge.
- **The check fails in its directory and passes in your working
  tree.** The check runs on the merge result in a new directory
  without any cache, and files the check command names, such as the
  settings of the sandbox, are those of the target
  (`docs/approve.md`). A tool the check needs stands outside the
  tree, and the sandbox has to read it; a new file that the check
  reads may need a place in the settings first, in a change of its
  own.
- **The check says `Read-only file system`, or cannot read a tool
  below your home directory.** The sandbox `srt` lets the check
  write the merge result and nothing else, also not `/tmp`, and
  read nothing else of your home directory, as
  `.synapse/sandbox.json` of the target says. Give the check a
  directory below the tree for what it writes, or widen the
  settings in a change of their own (`docs/init.md`, "The check and
  its sandbox"). A line founded before 1.4.0 names no settings
  file: its check has the limits of each person's own settings of
  `srt`, and writes nowhere without them, until a change brings the
  file and names it in the check with `--settings`.
- **`make: TMPDIR value /tmp/claude: No such file or directory`**
  at the start of a check in `srt`. The sandbox sets `TMPDIR` to a
  directory that need not exist, and `make` says so and goes on. It
  is no failure of the check. A `Makefile` that sets `TMPDIR` to a
  directory below the tree, as this repository's does, gives the
  check a place for its temporary files.
- **A change widens `.synapse/sandbox.json` and needs the wider
  limits itself, and its check fails.** The check runs with the
  settings of the target, never with those of the branch; the last
  line of `approve` names the files it took from the target. Merge the
  change of the settings first, in a change of its own, then bring
  the branch that needs them up to date.
- **`M3`: a path that the target changed as well.** Bring the branch
  up to the target, with a rebase or a merge of the target into it,
  and approve the new tip.
- **You hold no role of the change.** Your approval would count for
  four eyes only. The roles of a path are in `.synapse/rules.toml`
  of the target.

## `verify` and `check`

- **`M4: no approval that counts covers the role ...`.** A holder of
  that role has not approved the tip, or the approval does not count;
  the report names why for every approval it finds. Where it lists
  no approval although you approved, a commit was added on top of
  the approval: the new commit is the tip. Approve the new tip.
- **`M2`: a stale target.** After the approval was written, the
  target changed a path of the change. Approve again; where the
  merge is then refused by M3, bring the branch up to the target
  first.
- **`M5: no approval that counts carries Check: pass`.** Every
  approval was written with `--no-check`. Approve again without it.
- **`M2`: the base of the change is no ancestor of the target of
  the approval.** A part of the branch reached the target by another
  branch after you approved, so the change is another one now.
  Approve again.
- **`F2`: four eyes.** The rule file names two or more people with
  roles, so every change needs the approvals of two of them (F1),
  and one person approved. A second person approves.
- **`A3`.** The key is not in the signers of the judging
  configuration, its line lacks the namespace `synapse-approval`, or
  a hardware key signed without a touch.
- **An approval after which the branch moved (`W1`).** The approval
  names another commit than the tip below it. A rebase or an amend
  that carried the approval commit along does that. Approve the new
  tip.
- **A merge is invalid and not pushed yet.** Take it back:
  `git reset --hard <the last valid head>`; `verify` names that
  head. Then approve and merge again.
- **A merge is invalid and already on the target.** It stays
  invalid. The next merge has to be a repair: its approvals name the
  present head of the target, and the roles of everything that
  entered without approval approve it (I2). `synapse approve` shows
  what entered.
- **The exit status 3.** The line does not stand on the kept or
  named root, or leaves the kept head out (T3, L7). Find out first
  why the target moved. Only where it was set back on purpose,
  remove the kept head (`docs/verify.md`).
- **The exit status 4, root not pinned.** No root is named and the
  clone's configuration cannot be written. Name it with `--root`.
- **A shallow clone is refused (L6).** Fetch the whole history:
  `git fetch --unshallow`.
- **`L1: a commit on the line ... is no merge`: a squash, a rebase
  or a fast-forward on the target.** Each makes commits that no
  approval names, or no merge commit. Where it is not pushed, take
  it back as above and merge with `git merge --no-ff`; where it is,
  the next merge is a repair. Allow merge commits only on the forge.
- **`verify --key` is refused.** It takes the key as a string in the
  form of the signers, `"<type> <base64>"`, without the comment of a
  `.pub` file: `--key "$(cut -d' ' -f1,2 key.pub)"`.

## `init`

- **`srt` is not installed.** `init` founds nothing rather than
  write a bare check. Install the sandbox, or choose the other one
  with `--sandbox podman --image <image>`, or the bare check with
  `--no-sandbox` (`docs/init.md`).
- **`holds a key of the type ssh-rsa`**, or, where the private
  file is named, `holds no public key of a type that signs
  approvals`. An approval is signed with
  an Ed25519 or an ECDSA P-256 key, also on a hardware key
  (`docs/keys.md`). Make one with `ssh-keygen -t ed25519`; the key
  you use elsewhere stays as it is.
- **`git did not sign the root`.** `init` signs the root with your
  key, and Git asks for the passphrase at the terminal; without one
  it fails. Put the key into `ssh-agent` first.

## On macOS

`synapse` is supported on macOS and the project has not tried it
there (`README.md`). What is known to differ from Linux, none of it
tried:

- **The sandbox `srt`** holds a check by another means of the
  system there than on Linux. The settings are the same file; that
  a check which passes on Linux passes there is not shown. Where a
  check fails in the sandbox alone, run it once without `srt` to
  tell the check from the sandbox.
- **The sandbox podman** runs its containers in a virtual machine
  there. The check written by `init --sandbox podman` mounts the
  merge result, which lies below `~/.cache/synapse/check` (or below
  `XDG_CACHE_HOME`): the machine has to show that directory to the
  container, writable for the person.
- **A file system that folds case.** The judge reads the objects of
  Git and never the working tree, so a verdict is the same on every
  file system. A tree with two names that differ only in the case
  of their ASCII letters is refused everywhere (P8). Two names that
  differ in the case of another letter, or in the form in which a
  character is written, pass P8 and can be one name on such a file
  system. `approve` writes every file of the merge result as a new
  one: two such files end the run with the error of the system and
  the status 2 before the check, and `approve --no-check` remains;
  two such directories become one.
- **The temporary directory** is a long path below `/var/folders`,
  and `/tmp` is a link. A check or a sandbox setting that names
  `/tmp` may need the other name.

A report helps, also one that says all went well: what `go test
./...` says in a clone of the release, with the version of macOS,
of Git and of the sandbox.

## On the forge

- **The status never comes, and the merge waits.** No runner carries
  the label that `runs-on` names, or no runner is up.
- **The job fails at its fetch with `could not read Username`.** The
  forge shows nothing without a sign-in; the job fetches with its
  token (`docs/forge.md`).
- **The status is green and the merge is invalid all the same.** The
  status is of its moment: the target moved after the job ran. Run
  the job again before you merge (`docs/ci.md`).
- **The judging job cannot pass, and its repair cannot be merged.**
  An administrator lifts the rule against the push for one push of
  the approved merge (`docs/forge.md`).
- **The push of an approval to the branch of a fork is refused.**
  The contributor did not let the maintainer push there. Push the
  approved branch to the project and open a pull request of it
  (`CONTRIBUTING.md`, "A pull request from a fork").
- **A pull request of a fork stays open after its commits were
  merged.** They came through a second pull request, and the forge
  does not see that. Close the first by hand.
- **A pull request of a fork fails again after it was approved.**
  The contributor pushed after the approval, which names the tip it
  was written for. Fetch `refs/pull/<n>/head` and approve again.
- **The job of a fork is green and the pull request cannot be
  merged.** That job is the fork's own and has another name; the
  required status is the one of `pull_request_target`
  (`docs/forge.md`).

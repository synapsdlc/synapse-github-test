# Founding a line by hand

`synapse init` founds the line of a project (PDR-0005,
`docs/init.md`). A project can also found its line with Git alone, in
the steps below, for example with several people or rules from the
start. This repository was founded that way. The rules are `docs/rules.md`;
the numbers in brackets name them.

## Before you start: the keys

Every person who approves has an SSH key of their own, and a second
one as a backup. Make both before the founding:

```
ssh-keygen -t ed25519 -f ~/.ssh/id_approval -C approval
ssh-keygen -t ed25519 -f ~/.ssh/id_approval_backup -C backup
```

- Give each key a passphrase.
- Keep the backup key apart from the first: move its private file
  offline once its line stands in the signers, or make it on a
  hardware key with `-t ed25519-sk`. A role with one holder and one
  key is lost with that key (T4), and then no change of the signers
  can be approved any more.
- The types of key that count are listed in P7.
- An agent gets no key (F4).

To sign the root with Git in step 2, name the key to Git inside the
repository; a new project makes its repository first. The public file
is enough while the private key is in `ssh-agent`:

```
git init -b main <project>
cd <project>
git config gpg.format ssh
git config user.signingKey ~/.ssh/id_approval.pub
```

## 1. Write the configuration

Put two files into the tree:

- `.synapse/rules.toml`: the check command, the roles with the people
  who hold them, and in `default` the roles of every path that no
  rule matches (section 4, P3, P5).
- `.synapse/allowed_signers`: one line per key, with one literal
  principal, the option `namespaces="git,synapse-approval"` and the
  key (P7).

Both are regular files, no symbolic links (P5).

The line of a key is the person's principal, the option, and the
type and the key from the `.pub` file, without its comment. Choose
as principal a name that stays, such as an e-mail address (P7). Both
keys of a person stand under the same principal, one line each, so
they are one person:

```
mkdir -p .synapse
for key in ~/.ssh/id_approval.pub ~/.ssh/id_approval_backup.pub; do
  printf '%s namespaces="git,synapse-approval" %s\n' \
    'alice@example.org' "$(cut -d' ' -f1,2 "$key")"
done >> .synapse/allowed_signers
```

## 2. Make the root

The root is the lowest commit of the line whose tree holds a
configuration that the rules accept (L2). It has no parent or one.
It is trusted, not judged: nobody approves it.

In a new repository the first commit is the root:

```
git add .synapse/rules.toml .synapse/allowed_signers
git commit -S -m 'Found <project>'
```

In a repository with a history, the root is the commit that brings
the configuration onto the branch: a plain commit with one parent,
made the same way. No commit changes its id, and what lies below the
root is not judged (ADR-0007). The root is not a merge: a commit with
two parents that brings the configuration is an invalid root.

A configuration that the rules refuse founds nothing: `verify` passes
over such a commit as over the history, and says so. Correct the two
files in a further commit; that commit is then the root. Only a
rule file of a format that your `synapse` does not know stops it: it
says that a newer `synapse` is needed.

`-S` signs the root with Git. No rule asks for it; it shows who
founded the line. Verify it with the signers the root itself holds:

```
git -c gpg.ssh.allowedSignersFile=.synapse/allowed_signers verify-commit main
```

## 3. Publish the id of the root

```
synapse verify refs/heads/main
```

The first line of the report that starts with `root` names it; in a
new repository it is the first commit. From a clone alone a line cannot be told from a re-founded one (T3).
Write the id where people find it, such as the README, so that they
can compare it and name it to `verify --root`.

## 4. Open branches

A branch that was cut before the root merges like any other, without
a rebase, where it changed no path that the target changed since
(M3). Its approvals name a commit at or above the root as their
target (M1); `synapse approve` does.

## 5. From here on

Every commit on the line above the root is a merge with approvals
(L1, section 5): run the check of the target's rule file on the merge
result, approve the tip, and merge with a merge commit.

The merge result is there to try before anything is approved. Where
the branch and the target changed no path in common, Git's merge
gives the tree of the rules (M3, O4):

```
git checkout main
git merge --no-ff --no-commit <branch>
<the check of .synapse/rules.toml, such as make check>
git merge --abort
```

`synapse approve <branch>` runs the check on the merge result
itself and writes the approval (`docs/approve.md`). It refuses a
branch that changed a path the target changed as well: bring the
branch up to date and try again. Then merge:

```
git merge --no-ff <branch>
```

A commit pushed straight to the target, a squash and a rebase merge
make the line invalid, and it needs a repair (I2). Set the forge to
merge commits only and protect the target.

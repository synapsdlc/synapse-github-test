# Keys and the trust root

What an approval is worth rests on two things: the keys of the
people, and the root that names the first of them. This page says
how to keep both. The rules are `docs/rules.md`; the numbers in
brackets name them.

## The key of a person

- **One person, own keys.** An approval is signed with an SSH key in
  the namespace `synapse-approval` (A3). The signers,
  `.synapse/allowed_signers`, name the person's principal and the key
  on one line (P7). An agent gets no key (F4).
- **The types that count** are `ssh-ed25519`, `ecdsa-sha2-nistp256`
  and their `sk-` forms on a hardware key (P7).
- **A passphrase or a touch.** `synapse approve` signs after the
  typed line `yes`, and a program can type that line, or name the
  option `--yes`, which signs without the question. What keeps a
  program from signing is the key: a passphrase that you type, an
  agent that asks before every use (`ssh-add -c`), or a hardware key
  that wants a touch. A signature of a hardware key that states no
  touch does not count (A3).
- **With `ssh-agent`** name the public file to `approve`:
  `--key ~/.ssh/id_approval.pub`. The check of a change never sees
  the agent (`docs/approve.md`).

## A backup key

A role with one holder and one key is lost with that key (T4): no
change of the signers can be approved any more, and the line can
only be founded anew. So every person has a second key under the
same principal, one line each; two keys under one principal are one
person and give no four eyes (F2).

```
ssh-keygen -t ed25519 -f ~/.ssh/id_approval_backup -C backup
```

`synapse init` takes it as a second `--key`. Later it is a change of
the signers. Keep the private file apart from the first key:
offline, or on a hardware key.

## Add, replace and revoke a key

The signers change only by an approved merge, and every role of the
judging configuration approves it (P4).

- **Add** a key: a new line with the person's principal, the option
  `namespaces="git,synapse-approval"`, the type and the key, and
  nothing after the key: the comment of a `.pub` file makes the line
  one that the signers refuse (P7).

  ```
  git switch -c backup-key main
  printf '%s namespaces="git,synapse-approval" %s\n' 'you@example.org' \
    "$(cut -d' ' -f1,2 ~/.ssh/id_approval_backup.pub)" >> .synapse/allowed_signers
  git commit -am 'Add my backup key'
  git switch main
  synapse approve --key ~/.ssh/id_approval.pub backup-key \
    && git merge --no-ff backup-key
  ```

- **Revoke** a key: remove its line. From that merge on the key
  counts for nothing on every line that holds the merge, also not
  for approvals written before and not yet merged (P6). Merges below
  stay valid.
- **Replace** a key: add the new and remove the old in one change,
  approved with a key that still counts, such as the backup key.
- **A key that leaked** is revoked at once, with the backup key.
  `synapse verify --key "<type> <base64>" refs/heads/main` lists the
  merges the key took part in; read them again.

## A second person

A new person is a line in the signers and a name in a role of the
rule file, in one change (P5), which every role of the judging
configuration approves (P4). The person sends you the public file
of the key; you write both files:

```
git switch -c add-bob main
printf '%s namespaces="git,synapse-approval" %s\n' 'bob@example.org' \
  "$(cut -d' ' -f1,2 bob_approval.pub)" >> .synapse/allowed_signers
```

and in `.synapse/rules.toml` the principal in each role the person
holds:

```
[roles]
maintainer = ["you@example.org", "bob@example.org"]
```

```
git commit -am 'Add bob as a maintainer'
git switch main
synapse approve --key ~/.ssh/id_approval.pub add-bob \
  && git merge --no-ff add-bob
```

The line of the signers ends with the key. A comment after it, as a
`.pub` file carries one, is refused, and the text names what stands
after the key (P7); `cut` above leaves it out. The change is judged
by the configuration below it, so you approve it alone.

Mind what changes with that merge: as soon as the rule file names
two or more people with roles, every change needs the approvals of
two of them (F1, F2), whatever paths it touches and whatever roles
it needs. A person with a role for `docs/**` alone turns four eyes
on for every change, also one that touches no document. No setting
says that either of two is enough. Each person approves the same
tip on the branch, one approval above the other, with a key of
their own:

```
synapse approve --key ~/.ssh/id_approval.pub <branch>   # you
git push origin <branch>
# bob fetches the branch, approves it and pushes it again
synapse approve --key ~/.ssh/id_approval.pub <branch>   # bob
```

In a fresh clone bob names the root once, `--root <id>`, or runs
`synapse verify refs/heads/main` first and compares the root it
keeps ("The root" below).

A person leaves by the same kind of change: the line and the name
are removed. Back at one person, four eyes is not asked any more.

`synapse verify --key` takes the key as a string in the form of the
signers, `"<type> <base64>"`; `approve` and `init` take a file.

## The root

The root is the lowest commit of the line whose configuration the
rules accept (L2): the first commit of a new repository, or the
commit that `init` wrote onto a history. It holds the first
configuration (T1). It is trusted and not judged: everything above
it is judged from it. From a clone alone a line cannot be told from
one that somebody founded anew with other people (T3). So:

- **Publish the id of the root** where people find it apart from the
  repository's own files, such as a website, a release note or a
  package index, and in the README.

  `init` prints it, and the line `root` of a report names it:

  ```
  synapse verify refs/heads/main
  ```

  The lowest commit that Git shows is the root only where the
  project had no history when it was founded.

- **Name it** when you judge a clone you received:
  `synapse verify --root <id> refs/remotes/origin/main`. Such a run
  keeps nothing in a fresh clone. To approve there, name the root to
  `approve` as well, with `--root <id>`, or run `verify` once
  without `--root` and compare the root it keeps. In CI the
  id comes from a variable of the forge, never from a file of the
  repository (`docs/ci.md`).
- **Or keep it.** Without `--root` the first `verify` in a clone
  keeps the root it finds and the highest valid commit, and every
  later run refuses another root and a line that leaves the kept
  head out (L7). That guards a clone from its first run on, not
  before it.

## Hand trust over

Who holds a role, and with which key, changes only by a valid merge
(T2). The root stays the same; a project never needs a new root to
change its people.

A new root is needed only where no key of a role is left. That is a
re-founding: a new line, a new id to publish, and every clone that
keeps the old root refuses it until its owner removes the kept root
on purpose:

```
git config --local --unset synapse.root
git config --local --unset synapse.refs/heads/main.head
```

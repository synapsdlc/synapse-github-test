# The rules of the guarantee

Status: approved by the maintainer on 2026-12-27. A second model
attacks the rules by experiment before the maintainer decides (Q13),
and the maintainer answered every open choice. The rules follow the
decisions Q1 to Q11 of `ROADMAP.md`. Where the decisions left a gap,
the page marks the rule `[O<n>]`; section 9 holds these choices with
the maintainer's answers. O17 gathers clarifications that stand at
several rules.

The guarantee: a change reaches the target only with the signatures of
people who hold the roles its paths need, and anyone can check that
from a clone. `synapse verify` is the judge. Every rule below has a
number, so that a test can name it. Section 10 lists which rule has a
test that passes and which one that fails.

## 1. Terms

- **Target:** the protected branch, named by its full ref name:
  `refs/heads/<branch>` or `refs/remotes/<remote>/<branch>` `[O27]`.
  synapse reads exactly that ref and never looks a short name up as
  Git does, where a tag of the same name comes first. Its **line** is
  the chain of first parents from its head down to a commit without
  parents. A line **holds** a commit that is one of this chain; a
  commit that is reached only through a second parent is not on it.
- **Root:** the lowest commit of the line whose configuration is
  accepted (L2). It is the trust root. It has no parent, or one:
  the commits of the line under it are **below the root**, the
  history of a project from before it adopted synapse. They are not
  judged.
- **Merge:** a commit on the line with exactly two parents. The first
  parent is the commit below it on the line, the second is the top of
  the branch.
- **Approval commit:** a commit that states one person's approval
  (section 3).
- **Tip:** the commit of the branch that the approvals approve.
- **Rule file:** `.synapse/rules.toml`. **Signers:**
  `.synapse/allowed_signers`, in the format of OpenSSH.
- **Configuration:** the rule file and the signers as they stand in the
  tree of one commit, read from Git's objects. Both are regular files
  at exactly these paths (P5).
- **Person:** a principal in the signers. Two keys under one principal
  are one person.

## 2. The line

- **L1.** Every commit on the line above the root is a merge. A
  commit there with one parent or with more than two is invalid. No
  rule is asked of a commit below the root.
- **L2.** The root is the lowest commit of the line whose tree holds
  a configuration that P5 and P7 do not refuse `[O33]`. A commit
  below it that holds a rule file and no such configuration is
  history, like one that holds none: a rule file that was made
  wrongly is left behind by a commit above it that holds a corrected
  configuration, and that commit is the root. The report says how
  many such commits it passed over and what refuses the highest.
  Two more things are asked of the root, and where one fails it is
  an invalid root, with everything above it (L4); a higher commit
  never takes its place:
  - it has at most one parent. A commit with two can leave the root
    out of its line and still hold every commit of the target, so
    that a forge takes it for a fast forward (ADR-0007);
  - its tree holds nothing that P8 refuses `[O26]`: above a root
    with such a tree no merge could be valid.

  Nothing else is asked of the root: it is trusted, not judged. A
  line on which no commit holds an accepted configuration has no
  root: its lowest commit is invalid by L2, and the reason names
  the highest commit that holds a rule file and what refuses it.

  What is accepted depends on the format of the rule file (P5), and
  a later synapse may know a later format. So a rule file that
  states a format above the one this synapse knows is never passed
  over: the run ends without a verdict and says that a newer synapse
  is needed. The newer one may take that commit for the root.
- **L3.** A merge is judged with the **judging configuration**: the
  configuration of the **last valid commit**, which is the nearest
  commit below it on the line that is the root or a valid merge. The
  configuration the branch brings never judges its own merge.
- **L4.** After an invalid commit, every later commit on the line is
  invalid until a repair (section 7).
- **L5.** `verify` judges the whole line from the root up and reports
  the id of the root it stands on. It answers for commits on the line
  only; any other commit is "not on the line", which is neither valid
  nor invalid. A tag is judged by the commit it names, which has to be
  on the line of the target the caller names. For a commit below the
  root it answers "below the root", which is neither valid nor
  invalid either, and the report says how many such commits the line
  has and lists none of them `[O35]`. `verify` proves that a
  line is valid, not that it is the current one.
- **L6.** `verify` reads the history as it is: it ignores replacement
  refs, and it refuses a repository with grafts and a shallow clone.
  It takes the parents and the tree of a commit from the commit
  object itself, never from a commit-graph file, which can state
  others `[O27]`. It reads them as Git does: the tree is the first
  header, and the parents are the headers that follow it directly. A
  commit on the line, or a tip, that holds a `tree` or a `parent`
  header at another place is invalid `[O28]`: Git passes over such a
  header, and another reader could take it for the tree or a parent.
  So is one that names its tree or a parent by an id in upper case
  `[O39]`: Git reads it, and not every reader does.
  A commit that is headers alone, without the empty line before a
  message, is read as Git reads it, with an empty message; on the
  line or as a tip it is invalid as well `[O29]`: not every reader
  takes it for a commit. An object that ends directly after its
  `tree` header or after a `parent` header is no commit to Git, and
  so none to `verify` `[O30]`: the run ends without a verdict, as
  for an object the repository lacks. So is an object that does not
  start with its `tree` header, and one that names its tree or a
  parent by an id of another length than the repository's object
  format has `[O31]`.
  It reads objects through Git and computes no object id itself. A
  repository converted to another object format has another root.
  From a partial clone it loads nothing: an object that the clone
  lacks is an object the repository lacks `[O31]`.
  Below the root `verify` follows the first parents down to the
  commit without parents and reads of each commit whether it holds
  an accepted configuration. It has to read them in one way
  `[O35]`: a commit there with a header at another place or an id
  in upper case, as above, and a tree on the way to the rule file
  that Git's strict checks refuse or that is no tree, end the run
  without a verdict. So does a commit there whose entry at the path
  of the rule file or of the signers is a directory and names an
  object that is no tree: a reader that takes the object without the
  mode finds a file. Another reader could find another root there.
- **L7.** `verify` keeps the head `[O24]`: the **kept head** is the
  highest valid commit of the line that a run judged, written into
  the clone's own Git configuration under the full name of the target
  (`synapse.<target>.head`). Every later run refuses a line that does
  not hold the kept head (section 1). So a line that leaves out a
  merge at or below the kept head is refused in that clone; a merge
  above it is not protected. The details `[O27]`:
  - **Writing.** A run writes the head only when the line it judged
    holds the kept head or none is kept, and only upwards: it takes
    the lock of the configuration file, reads the kept head again
    and writes the new one only when the new one's line holds it.
    Where another run holds the lock, it waits for it up to one
    second `[O29]`. A
    run that refuses a line by L7 or T3 writes nothing, neither root
    nor head. Only `verify` writes them; `check` and `approve` never
    do.
  - **Reading.** Root and head are read from the repository's own
    configuration file alone: not from the command line or the
    environment, not from a file it includes, not from a worktree's
    file and not from the user's or the system's. Each has exactly
    one value, the full id of a commit that the repository holds. A
    key with several values, another value or a commit that is
    missing refuses the line.
  - **The root.** The kept head belongs to the kept root, and a kept
    head without a kept root refuses the line in every run, also one
    with `--root` `[O31]`. Where a root is kept, a run with `--root`
    reads and writes the kept head only when the named root is the
    kept root; otherwise it keeps nothing and says so.
  - **The refusal** has an exit status of its own. Where the head of
    the line is a commit of the kept head's line, `verify` says that
    the target is behind. Otherwise it names the merges of the kept
    head's line that the refused line leaves out, and among them
    every change of the configuration (P4). They are merges above
    the root.
  - **Nothing kept.** Where the clone's configuration cannot be
    written, nothing is kept and `verify` says so; a clone that is
    made anew for every run keeps nothing. After the target was set
    back on purpose (section 7), a person removes the kept head by
    hand, and the next run trusts the line it finds as a first run
    does.

## 3. An approval

An approval is an empty commit on the branch, written by
`synapse approve` with `git commit-tree`, so that no hook runs. Its
message has this form, byte for byte `[O1]`:

```
Approve <tip, full id>

Approves: <tip, full id>
Target: <target commit, full id>
Role: <role>
Check: <pass or none>
Approver: <principal>

-----BEGIN SSH SIGNATURE-----
<the signature, as ssh-keygen -Y sign writes it>
-----END SSH SIGNATURE-----
```

The signature is made in the namespace `synapse-approval` over these
bytes `[O2]`, each line ended by one line feed, every id full, in
lower case and in the object format of the repository:

```
synapse-approval 1
root <root, full id>
approves <tip, full id>
target <target commit, full id>
role <role>
check <pass or none>
approver <principal>
```

An approval names one role or several `[O3]`. Each role has its own
`Role` trailer and its own `role` line; the roles stand in ascending
order of their bytes, each once `[O11]`. A **role name** is made of
lower case letters, digits and hyphens and starts with a letter or a
digit.

- **A1.** The commit object of an approval has exactly the headers
  `tree`, `parent`, `author` and `committer`, each once and in this
  order, and nothing else: no second parent, no signature of Git, no
  encoding, no other header. Its tree equals its parent's tree. The
  object passes the strict checks of `git fsck` for a commit, as the
  installed Git performs them; the documents name the lowest version
  of Git that `verify` was tested with. `author` and `committer`
  count for nothing; the person is named by `Approver`.
- **A2.** Its message has exactly the form above: the trailers in
  this order, each once but `Role`, which stands once per role,
  nothing added, no carriage return, one line feed at the end. The
  subject and `Approves` name the same id. Every id is full, in lower
  case and of the length of the repository's object format. The roles
  are role names, in ascending order of their bytes, each once.
  `Check` is `pass` or `none`. `Approver` has the form of a principal
  (P7). The signature stands in its canonical armour: lines of 70
  characters, nothing after the end line, no bytes after the
  signature inside it. The fields inside the armour are fixed as
  well `[O18]`: the version 1, a public key of a type that P7 names,
  the namespace `synapse-approval`, an empty field `reserved` and the
  hash `sha512`; the base64 stands in its one canonical spelling,
  and a number inside the value of the signature in its shortest
  form.
  synapse parses the message with its own parser, not Git's.
- **A3.** The signature verifies over the bytes built from the
  trailers and the root of the line, in the namespace
  `synapse-approval`, for the principal that `Approver` names, with the
  signers of the judging configuration. A signature of a key of an
  `sk-` type verifies only when its flags state that the user was
  present `[O27]`; `ssh-keygen -Y verify` does not ask this. A
  signature of an Ed25519 key verifies only when the key is a point
  of prime order `[O28]`: under another key, signatures verify that
  need no private key, also with `ssh-keygen`.
- **A4.** The person named by `Approver` holds every role the approval
  names, in the rule file of the judging configuration. If they do not
  hold one of them, the whole approval is invalid: a signed statement
  is never read in part.
- **A5.** A commit that fails A1 or A2 is not an approval, whatever
  it says and whoever signed it: on the walk of W1 it is itself the
  tip. An approval that fails A3 or A4 stays an approval and does not
  count (section 5). A Git signature makes no commit an approval.
- **A6.** An approval is never identified or counted by the id of its
  commit. Approvals count by person and role: two approvals of one
  person for one tip count as the union of their roles.
- **A7.** An approval cannot be withdrawn `[O14]`. The old tip and its
  approvals stay objects that anyone can push again. An approval ends
  when the target changes one of the paths of its change (M2), or
  when its key or one of its roles is taken away (A3, A4), on every
  line that holds the merge which does so.

## 4. Roles from paths

The rule file names the version of its format, the check command, the
roles with the people who hold them, the roles of a path that no rule
matches (`default`), and rules that map path patterns to roles
`[O16]`:

```toml
synapse = 1

check = ["srt", "--settings", ".synapse/sandbox.json", "--", "make", "check"]

default = ["maintainer"]

[roles]
maintainer = ["alice@example.org", "bob@example.org"]
docs       = ["carol@example.org"]

[[rule]]
paths = ["docs/**", "*.md"]
roles = ["docs"]
```

The check is a program with its arguments; no shell reads it. In a
pattern `*` matches inside one segment of a path and `**` stands for
whole segments (P9). So `*.md` matches in the top directory only and
`**/*.md` everywhere.

- **P1.** The **base** of a change is the one merge base of the tip
  and the merge's first parent. The **paths of a change** are the
  entries in which the tree of the tip differs from the tree of the
  base, compared entry by entry, without rename detection `[O4]`: a
  file added, deleted or changed, a changed mode, a symbolic link, a
  submodule. A deleted file and both names of a renamed file are
  paths. A path names a **leaf** of the tree, which is a file, a
  symbolic link or a submodule, by its full name from the top; a
  directory is never a path `[O19]`. Where a directory takes the
  place of a file, or a file that of a directory, the paths are the
  file and every leaf below the directory. The paths are the raw
  bytes of the tree.
- **P8.** A merge is invalid when its tree holds a path that is not
  valid UTF-8, a path with a byte below 0x20 or the byte 0x7F, or a
  directory with two entries whose names differ only in the case of
  the ASCII letters. Nothing else of Unicode is judged: no normal
  form and no case of other letters. A merge is invalid as well when
  its tree holds a directory without an entry, or a tree that fails
  the strict checks of `git fsck`, such as one entry twice or a mode
  that Git does not write `[O19]`: readers of such a tree disagree
  about its leaves. For the same reason a merge is invalid when the
  tree of its tip or of its merge base fails those checks, or holds
  a directory that is no tree `[O28]`: the approver's Git would show
  another change than the one that is judged.
- **P2.** Every rule whose pattern matches a path adds its roles. The
  roles a change needs are the union over all its paths.
- **P3.** A path that no rule matches needs the roles of `default`
  `[O5]`. So every path needs at least one role, and `default` adds
  nothing to a path that a rule matches. A rule file may hold no rule
  at all.
- **P4.** A change of the rule file or of the signers needs every role
  the judging configuration names `[O6]`. This rule is built in: no
  rule file switches it off, whatever the rules and `default` say for
  these two paths.
- **P5.** A rule file is read strictly. It holds exactly these keys:
  - `synapse`, the integer 1: the **format** of the configuration,
    which is not the version of the program;
  - `check`, a list of one or more strings, the first not empty;
  - `default`, a list of one or more roles;
  - `[roles]`, a table of one or more roles, each with a list of one
    or more holders;
  - `[[rule]]`, no table, one or several, each with `paths`, a list of
    one or more patterns (P9), and `roles`, a list of one or more
    roles.

  It is refused when it does not parse as TOML 1.0.0, lacks one of
  the first four keys, holds another key at the top or in a rule,
  gives a key another type, names a role that is no role name
  (section 3), names in a rule or in `default` a role that `[roles]`
  does not define, or names a holder who is not a principal of the
  signers beside it. It is judged by the data it states and not by
  its spelling `[O20]`: a table written inline or with dotted keys is
  the same table, and a value that a list names twice counts once. It
  is refused as well when it names a holder who has no key that
  signs approvals (P7) `[O21]`: a role without such a holder could
  approve no change of the configuration again (P4), and a person
  without one could never be the second of four eyes (F2). A
  configuration is
  refused in the same way when its rule file or its signers is
  missing or is anything but a regular file, such as a symbolic link.
  A merge that brings a refused configuration is invalid.
  The format is raised by every change of what P5 or P7 accept, so
  that a synapse which does not know a format can tell (L2). A rule
  file of a format above 1 states it in its first line, as
  `synapse = <number>` in decimal digits and nothing else, where a
  synapse of an earlier format reads it without parsing the rest. A
  rule file that states a number above 1 in another way, in a later
  line or with other bytes in the first, is accepted by no synapse of
  any format, so that two versions never read two formats from one
  file. A
  synapse accepts a configuration of an earlier format exactly as the
  versions of that format did `[O33]`.
- **P9.** A pattern is one or more segments joined by `/`. A segment
  is `**`, or one or more bytes in which `*` stands for any run of
  bytes without `/`, also an empty run, and every other byte stands
  for itself. `**` stands for no segment, one or several whole ones.
  A pattern matches a path when it matches the whole path, byte for
  byte. So `docs/**` matches every path below `docs` and the path
  `docs` itself `[O19]`: a file, a symbolic link or a submodule in the
  place of the directory needs the same roles. A pattern is refused,
  and its rule file with it (P5), when it is empty, starts or ends
  with `/`, holds an empty segment, holds `**` beside other bytes in
  one segment, or holds `?`, `[`, `]`, `!`, a backslash or a byte
  below 0x20.
- **P7.** The signers are a strict part of OpenSSH's format `[O12]`.
  Every line ends with one line feed, and the file holds no carriage
  return. A line is empty, or starts with `#` and is a comment, or
  holds one literal principal and one key: the principal, then
  optionally `namespaces="<names>"`, then the type of the key, then
  the key in base64, each parted from the next by one space, and
  nothing after the key. A principal is one or more of the bytes
  0x21 to 0x7E without the comma, the double quote `"`, the single
  quote `'`, the backslash and the pattern characters `*`, `?` and
  `!`, and it does not start with `#` `[O22]`. `<names>` is a list
  of namespaces parted by commas, without patterns, each made of the
  bytes of a principal; the option is written with double quotes, as
  shown. A
  key whose line has the option signs an approval only when the list
  names `synapse-approval`. No other option is allowed. The key
  stands in the one canonical spelling of its base64, with padding,
  and the type it holds inside is the type its line states. Two keys
  are the same key when their decoded bytes are equal `[O22]`, and
  also when they hold the same point of the same curve under a plain
  and an `sk-` type or with two applications `[O28]`: one private
  key signs for both. The application of an `sk-` key holds no zero
  byte, at which OpenSSH would end it `[O28]`. A key under which
  no signature can verify is refused `[O29]`: an Ed25519 key that is
  no point of prime order (A3), an ECDSA key that is no point of its
  curve. A key
  stands on one line only `[O27]`, and so under one principal only; a
  person may have several keys, one line each. Principals are compared byte for byte. Signers with
  a pattern, a list of principals, a certificate authority or a date
  of validity are refused like a rule file that does not parse (P5).

  <!-- answered: maintainer, 2026-12-27 -->
  The types of key that count are `ssh-ed25519`,
  `sk-ssh-ed25519@openssh.com`, `ecdsa-sha2-nistp256` and
  `sk-ecdsa-sha2-nistp256@openssh.com`; a line with another type is
  refused.
- **P6.** A key counts while it stands in the signers of the judging
  configuration. A key is revoked by removing its line, which is a
  change under P4 `[O7]`. From that merge on the key counts for
  nothing on every line that holds the merge, also not for approvals
  written before and not yet merged.
  Merges below that change stay valid: no verdict changes afterwards.
  Dates decide nothing.

## 5. A valid merge

- **W1.** Walk down from the second parent of the merge. Every commit
  that has the form of an approval (A1, A2) is taken as one; the
  first commit that has not, is the tip. A commit with two parents, a
  commit that changes a file, a commit with another message: each is
  itself the tip. An approval names this tip in `Approves`; one that
  names another commit does not count.

An approval **counts** when its signature and its roles hold (A3,
A4), it names the tip in `Approves` (W1), and its `Target` passes M1
and M2. An approval that does not count is reported and changes nothing
else: one stale or broken approval does not spoil the others.

- **M1.** The `Target` of an approval that counts names a commit on
  the line at or below the merge's first parent, and at or above the
  root `[O36]`: a commit below the root is not judged, and no
  approver was shown it as a state of the target. The base of a
  change (P1) may lie below the root, so a branch that was cut
  before the root merges without a rebase where M3 holds.
- **M2.** None of the paths of the change (P1) differs between that
  `Target` and the merge's first parent, and the base of the change
  (P1) is that `Target` or an ancestor of it `[O32]`: the change that
  is merged is the change the approver was shown.
- **M3.** The merge is computed by synapse, not by Git, so that no
  setting, no attribute file and no version of Git changes it:
  - the tip and the first parent have exactly one merge base, and the
    tip is not an ancestor of the first parent;
  - none of the paths of the change (P1) differs between the base and
    the first parent, and none lies above or below a path that does.
    A path lies above another when it, followed by `/`, begins the
    other: `docs` lies above `docs/a.md`;
  - no side adds a leaf below a directory that the other side
    emptied `[O25]`: a directory that holds leaves in the base and
    none in the first parent, below which the tip holds a leaf that
    the base does not, or the same with tip and first parent
    exchanged;
  - the **merge result** is the tree of the first parent with the
    entries of the change put in place; a directory that is left
    without a leaf goes with its last leaf. The tree of the merge
    equals it by its object id; a merge commit that changes anything
    else is invalid.
- **M4.** The approvals that count cover every role the change needs
  (P2, P4).
- **M5.** At least one approval that counts carries `Check: pass`.
  `pass` is the word of the approver that `synapse approve` ran the
  check of the target's configuration, never the one the branch
  brings, on the merge result and it passed; `none` says it was not
  run.
- **M6.** Four eyes holds (section 6).

A status of the forge, the person who pressed the merge button, the
message of the merge and its signature count for nothing.

## 6. Four eyes

- **F1.** Four eyes applies when the rule file of the judging
  configuration names two or more people with roles.
- **F2.** Then the approvals that count come from at least two
  different people. Every valid approval counts for this, also one for
  a role the change does not need `[O10]`. People are compared by
  principal, not by key.
- **F3.** With one person, that person's own approvals are enough.
  `verify` says that four eyes was not required.
- **F4.** A Git signature on a commit of the branch counts for nothing,
  on the tip as on any other: Git makes one without the person meaning
  to approve, as on a rebase. An agent holds no key and no role.

## 7. An invalid merge and its repair

- **I1.** An invalid commit on the line changes no judging
  configuration: every later merge is judged by the configuration of
  the last valid commit (L3).
- **I2.** A **repair** is a merge above invalid commits that is valid
  under that configuration, with two additions `[O8]`:
  - its paths are the paths of its change (P1) together with every
    path in which the tree of its first parent differs from the tree
    of the last valid commit, so the roles of everything that entered
    without approval approve the repair;
  - every approval of a repair names the repair's first parent as its
    `Target`. An approval written before the invalid commits says
    nothing about them and repairs nothing.
  `synapse approve` shows the person what entered without approval
  since the last valid commit. A repair may keep it or take it back;
  it needs these roles either way.
- **I3.** From a repair on, the line is valid again, and the repair is
  the last valid commit for the merges above it. The invalid commits
  below it stay invalid and are reported.

The last valid commit is found on the line as it stands (L3). A commit
that is pushed onto the target and whose first parent is not the
commit the target held before changes the line below itself `[O24]`:
merges that were on the line are off it, and the last valid commit
can be an old one. Such a commit can itself be valid: it is judged by
the configuration of that old commit, in which keys and roles that a
merge above it took away count again (P6). Where it is invalid, a
repair under that configuration may be impossible, because it names
people and keys that are gone. `verify` refuses such a line in every
clone that keeps a head it leaves out (L7). In both cases whoever may
do so on the forge sets the target back to the commit it held before;
the commits of both lines stay in the repository.

## 8. The trust root and its handover

- **T1.** The root is the trust root. Its configuration names the first
  people and their keys; `init` writes it.
- **T2.** Trust is handed over only by a valid merge: whoever holds the
  roles, and with which key, changes only by a change of the rule file
  or of the signers, which every role approves (P4).
- **T3.** A re-founding is a line with another root. From a clone
  alone it cannot be told from the original, so `verify` has to be
  told the root `[O9]`. Neither a named nor a kept root chooses the
  root: every run finds the root from the line, down to its lowest
  commit (L2), and compares `[O34]`. The refusal says where the
  other commit lies: above the root of the line, below it, or the
  target is behind, its head a commit of the history below the named
  or kept root.
  A line that does not hold the named or kept root is refused before
  its own root is searched: nothing in that line, which whoever can
  push may have written, turns the refusal into a run without a
  verdict or makes the run pay for it. A line without a root (L2)
  refuses a named or kept commit above its lowest and says that it
  has no root.
  - `verify --root <id>` refuses a line whose root is not the named
    commit; the named root decides, and the kept one is neither read
    nor changed. What such a run does with the kept head, L7 says;
  - without a named root, the first run of `verify` in a clone keeps
    the root it found in the clone's own Git configuration
    (`synapse.root`) and says so; every later run refuses another
    root, with the exit status of L7. The kept root is read and
    written as L7 says;
  - where no root is named and none can be kept, because the clone's
    configuration cannot be written, `verify` answers "root not
    pinned" with an exit status of its own, which is neither valid
    nor invalid `[O13]`. So does a first run that finds another root
    kept when it holds the lock, because another run kept its own
    meanwhile `[O30]`.
- **T4.** A role with one holder and one key is lost with that key.
  The documents recommend a second holder or an offline backup key for
  every role; no rule enforces it.

## 9. The choices and their answers

Each was a proposal where the decisions left a gap. The maintainer's
answer stands at the marker.

<!-- answered: maintainer, 2026-12-27 -->
- **O1. The message of an approval commit.** Answer: the whole commit
  is fixed, not only its message (A1, A2), so that what an approval is
  can be decided from the object alone and an approval carries no
  other content.

<!-- answered: maintainer, 2026-12-27 -->
- **O2. The signed bytes.** Answer: yes, these lines, one `role` line
  per role, without a branch name. Every id is full, lower case and
  in the object format of the repository. That an approval counts on
  every line that holds its target (a fork, a release branch cut
  above the target, projects cloned from one root) is a known
  property and goes into the threat model.

<!-- answered: maintainer, 2026-12-27 -->
- **O3. One role per approval.** Answer: no. One approval of a person
  names every role they approve in, so a person writes one approval
  commit per tip. How the roles are written is O11.

<!-- answered: maintainer, 2026-12-27 -->
- **O4. What "the branch's paths" are.** Answer: P1 and M3, a merge
  of synapse's own definition. Where the target and the branch
  changed the same file, the branch is brought up to date and
  approved again; Git's merging of lines inside one file is not
  used for the merge into the target. Where M3 accepts a change,
  Git's merge with its own settings gave this tree in every case the
  attacks tried; no rule rests on that, and a merge with another tree
  is invalid whoever made it (O25).

<!-- answered: maintainer, 2026-12-27 -->
- **O5. A path without a rule.** Answer: it needs the roles the rule
  file names in `default`, and every rule file names them (P3, P5).
  No path is without a role, so a repair can always be approved
  (I2).

<!-- answered: maintainer, 2026-12-27 -->
- **O6. Who approves a change of the rule file and the signers.**
  Answer: every role, always, built in. Dropping a rule can take a
  role's say as surely as changing its holders, so no kind of change
  to these files is cheaper than another.

<!-- answered: maintainer, 2026-12-27 -->
- **O7. Revoking a key.** Answer: remove the line, nothing else. What
  was merged with the key before stays valid and is undone by a normal
  change. `verify` can list the merges a key took part in, as a report
  without a verdict. A line that forks below the removal still accepts
  the key: `verify` proves that a line is valid, not that it is the
  current one; the threat model names this.

<!-- answered: maintainer, 2026-12-27 -->
- **O8. What a repair has to cover.** Answer: I2 with both additions.
  Without the second, an approved change that was never merged could
  repair an invalid push its approver never saw, also one that changes
  the configuration.

<!-- answered: maintainer, 2026-12-27 -->
- **O9. A re-founding without a named root.** Answer: T3, the root is
  named or kept at the first run, as SSH keeps a host's key. The first
  clone trusts what it gets; a project publishes the id of its root so
  that people can compare it.

<!-- answered: maintainer, 2026-12-27 -->
- **Four eyes (Q5).** Answer: two approvers. A Git signature on the
  tip counts for nothing (F4): a colleague's routine signed commit on
  a shared branch would satisfy it without anyone but the author
  having read the change.

<!-- answered: maintainer, 2026-12-27 -->
- **O10. Which approvals count for four eyes.** Answer: every valid
  approval, also one for a role the change does not need. The needed
  roles are covered in any case (M4); the second person has seen the
  change and need not be responsible for its paths. A project that
  wants a second responsible person gives every role two holders.

<!-- answered: maintainer, 2026-12-27 -->
- **O11. How several roles stand in one approval.** Answer: one `Role`
  trailer and one `role` line per role, in ascending order of bytes,
  each once; role names of lower case letters, digits and hyphens; an
  approval that names a role its person does not hold is invalid as a
  whole. `synapse approve` names the roles the change needs and the
  person holds; where they hold none of these and four eyes is still
  missing, it names the roles they hold (O10). A person who loses a
  role approves open changes again; merged changes stay valid.

<!-- answered: maintainer, 2026-12-27 -->
- **O12. The format of the signers.** Answer: the strict part of P7.
  In OpenSSH's full format one key can speak for other people, through
  a pattern, a list of principals or a certificate authority, and a
  date of validity makes a valid history invalid later. Certificates
  are a matter of stage 3, with the identity provider.

<!-- answered: maintainer, 2026-12-27 -->
- **O13. The root in CI.** Answer: `check` on a pull request judges
  against the target as the forge holds it and asks for no root;
  `verify` over the whole line needs one from outside the history.

<!-- answered: maintainer, 2026-12-27 -->
- **O14. How long an approval holds.** Answer: A7, without a limit. An
  approved change that was dropped stays mergeable until the target
  changes one of its paths; a project that wants to end it changes
  such a path. The target can also change outside those paths in a way
  that changes what the approved change means. Both are known
  properties and go into the threat model.

<!-- answered: maintainer, 2026-12-27 -->
- **O15. A repository with a history.** Answer: for 1.0.0 the root is
  always a commit without parents (L1, L2). A project with a history
  founds a new line: `init` writes a root that holds the present state
  of the files, and the earlier history stays beside it under a name
  of its own. A root with parents, the lowest commit of the line whose
  configuration parses, is kept in mind for a later version.
  From 1.2.0, O33 and O37 take the place of this answer.

<!-- answered: maintainer, 2026-12-27 -->
- **O16. The form of the rule file.** Answer: the form of section 4,
  read strictly (P5). Rules only add roles and no pattern takes one
  away: where one role alone is to approve a directory, the project
  gives that directory a rule of its own. A new directory needs the
  roles of `default` until it has a rule (P3).

<!-- answered: maintainer, 2026-12-27 -->
- **O17. Clarifications from the attack.** Answer: accepted as one
  list. `verify` reads the true history (L6); an approval that
  does not count does not spoil the others (section 5); the check
  comes from the target's configuration (M5); the configuration is
  read from Git's objects as regular files (section 1); odd path
  names are refused (P8); a tag has to be on the line, and a commit
  off the line gets no verdict (L5); objects are read through Git
  (L6). Known properties for the threat model: the target can change
  outside the paths of an approved change, an approval counts on
  every line that holds its target, and two principals of one human
  being cannot be told apart.

<!-- answered: maintainer, 2026-12-27 -->
- **O18. The fields of the signature.** Answer: A2 fixes them. The
  armour holds a field `reserved` that `ssh-keygen` does not read, so
  an approval could carry content there that nobody approved; and a
  second hash would give two spellings of one approval. With the
  fields fixed, only the key and the value of the signature differ
  between two approvals of the same statement. With an ECDSA key
  anyone can still make a second value from a first; approvals are
  not counted by their commit (A6), so it gains nothing.

<!-- answered: maintainer, 2026-12-27 -->
- **O19. A directory is no path.** Answer: P1 names leaves only, so
  that a change has the same paths whether a tool lists a new
  directory as one entry or as its files. `docs/**` matches `docs`
  itself (P9), so that a submodule or a link in the place of a
  directory does not fall back to `default`.

<!-- answered: maintainer, 2026-12-27 -->
- **O20. The rule file as data.** Answer: TOML 1.0.0, judged by the
  data it states; no other key at the top or in a rule; a value named
  twice in a list counts once. Two parsers then agree on every file.

<!-- answered: maintainer, 2026-12-27 -->
- **O21. A configuration nobody can change.** Answer: P5 refuses a
  holder who has no key that signs approvals. Without it, a line of
  the signers with `namespaces="git"` for the only holder of a role
  parses, and no change of the configuration is valid ever after
  (P4); the same line for one of two people leaves four eyes out of
  reach for every change (F2). A lost key stays the matter of T4.

<!-- answered: maintainer, 2026-12-27 -->
- **O22. Principals and keys, byte by byte.** Answer: P7 names the
  bytes of a principal, both quotes and the backslash excluded, and
  compares keys by their decoded bytes in one spelling of base64.
  Without it, one key could stand under two principals in two
  spellings.

<!-- answered: maintainer, 2026-12-27 -->
- **O23. Which rule has which fixture.** Answer: the three lists of
  section 10. The test of increment 2 that no rule lacks a fixture
  reads them from this page.

<!-- answered: maintainer, 2026-12-27 -->
- **O24. A commit on a foreign first parent.** A merge whose first
  parent is an old commit of the line and whose branch holds the
  present head is a fast-forward for Git, and it is valid under the
  configuration of that old commit: a key that was removed above it
  approves again. A second model showed it by experiment, and that no
  rule about the shape of the history closes it. Answer: the kept
  head (L7), as T3 keeps the root. A history alone holds no record of
  what the target held before; a clone that judged before does. The
  gap is closed in such a clone for every merge at or below its kept
  head. It stays open for the merges above the kept head, and in a
  clone made anew for every run, as in CI; there only the forge
  prevents the push. The threat model names that.

<!-- answered: maintainer, 2026-12-27 -->
- **O25. A leaf below a directory the other side emptied.** A second
  attack showed that the sentence of O4 on the forge's merge did not
  hold: where the target renames a directory and the branch adds a
  file to it, Git stops with a conflict or moves the file, by a
  setting, and M3 put it at the old place. Answer: M3 refuses the
  case in both directions and the branch is brought up to date, so
  that `check` and the forge say the same. Correcting the sentence
  alone would have left a change that `check` calls mergeable and
  the forge cannot merge.

<!-- answered: maintainer, 2026-12-27 -->
- **O26. The tree of the root.** P8 judges the whole tree of every
  merge, and the root was not judged: above a root with two names
  that differ only in case, or with a name that is not UTF-8, every
  merge was invalid. Answer: L2 asks P8 of the root, so `init`
  refuses such a tree at the start and the project cleans it up
  before it founds the line. P8 stays a rule about the whole tree;
  the other way, to judge only what a change adds, would have let
  such names stay for good.

<!-- answered: maintainer, 2026-12-27 -->
- **O27. Clarifications from the second attack.** Answer: accepted
  as one list. The target is a full ref name and is read exactly
  (section 1): a tag named like the branch came first in Git's
  lookup, and the kept head stood under every spelling of the name
  apart. A line holds a commit of its first parents only (section
  1): the merge of O24 has the kept head as an ancestor. A
  commit-graph file is not read (L6). L7 says when root and head are
  written, where they are read, how `--root` meets them and what a
  refusal names: a refused run wrote the attacker's head, two runs
  at once moved the head down, and Git's configuration prefers the
  command line, the environment and included files. A key stands on
  one line (P7): with two lines of one principal, `ssh-keygen`
  takes the first and the order decided. A signature of an `sk-`
  key states that the user was present (A3). A failing fixture of
  L7 and T3 is more than a history (section 10).

<!-- answered: maintainer, 2026-12-27 -->
- **O28. What the two reviews of `verify` found.** Answer: accepted
  as one list.
  - L6: a second `tree` header, or a `parent` header after the
    committer, was read where Git reads the first tree and the
    parents that follow it. A merge with two trees was valid, and
    Git checked out the tree nobody judged. The other way, to read
    as Git and say nothing, leaves the commit to whatever a third
    reader makes of it.
  - P8: a tip whose tree held one name twice showed the approver
    the first entry and the judge the last. P8 named the tree of the
    merge only. The tree of the first parent is not asked: what a
    repair leaves on the line is its own tree, which P8 holds.
  - A3: an Ed25519 key of small order, or with a part of small
    order, verifies signatures that its line's person did not write.
    The line looks like any other. Its signatures do not verify;
    since O29, P7 refuses the key. An ECDSA key that is no point of
    the curve is treated alike.
  - P7: one key under a plain and an `sk-` type stood on two lines
    and so under two principals.
  - P5: lists and inline tables more than 32 deep, and a key of more
    than 32 parts, are refused like a file that does not parse; a
    rule file needs three. A line ending inside a multi-line string
    is read as a line feed, so that two parsers agree (O20).

<!-- answered: maintainer, 2026-12-27 -->
- **O29. What increment 2a changed.** Answer: accepted as one list;
  for L6 the maintainer chose "invalid" over reading the commit as
  Git does and saying nothing.
  - P7: a key under which no signature can verify is refused, and
    with it the configuration (P5). Before, such a key passed P7 and
    counted as a holder's key for P5, so a role looked held that
    nobody can use. The other way, to let the line stand and count
    it for nothing, needs the same question in P5 and says less.
  - L6: a commit that is headers alone ended the run without a
    verdict, where Git reads an empty message. It is read as Git
    reads it; on the line or as a tip it is invalid, like a commit
    with a header at an odd place (O28). Below a tip it is only
    walked over.
  - L7: of two first runs at once on one clone, the one that lost
    the lock of the configuration file kept nothing and answered
    "root not pinned". A run waits up to one second for the lock.
    The plan did not name this; a test of two runs at once found
    it. The other way is to leave the answer and to document it.

<!-- answered: maintainer, 2026-12-27 -->
- **O30. What the review of increment 2a found.** Answer: accepted
  with the plan of increment 2b.
  - L6: since increment 2a a commit that ends directly after its
    tree or after a parent was read, with that tree and those
    parents. Git refuses it, because it needs a byte after each of
    these lines. Below a tip the run walked over it and gave a
    verdict over a history that Git cannot walk. Where a last
    `parent` line has no line feed, Git reads a commit without that
    parent; `verify` gives no verdict there either.
  - T3: of two first runs at once on two targets that stand on two
    roots, the second found the first one's root kept, wrote nothing
    and answered "valid", with no root named or kept for its line.

<!-- answered: maintainer, 2026-12-27 -->
- **O31. What the review of the whole judge found.** Answer: accepted
  with the plan of increment 2d; the maintainer decided L7 and the
  partial clone.
  - P8: what the judge keeps for a tree by its id held "no entry"
    only for a tree below the top. After the tree without entries
    was judged at the top, as the base of a change, a merge with a
    directory without an entry was valid. The rule did not change.
  - L6: an object that starts with a line that goes on was read as
    a commit without tree and parents, and a tree or a parent of 64
    digits in a sha1 repository as an id. Git reads neither ("bogus
    commit object", "bad parents"). Below a tip the run walked over
    them and gave a verdict; it gives none, as O30 has it.
  - L6: in a partial clone Git loaded the objects that the clone
    lacks from its remote while `verify` ran. The loading is
    switched off. The other way, to refuse such a clone like a
    shallow one, refuses clones that hold all the run reads.
  - L7: the two sentences on the root pulled apart for a run with
    `--root` in a clone that keeps a head and no root, and the run
    judged without the head. `verify` never writes a head without a
    root, so a person or a program made that state; the run stops
    until a person removes the head.
  - A1, P8: a `git hash-object` that was killed without a word
    counted as a check that passed, and one that failed for another
    reason as a check that failed. Only what Git says of a check is
    an answer; otherwise the run ends without a verdict.

<!-- answered: maintainer, 2026-12-29 -->
- **O32. The base of a change moves after an approval.** Answer: the
  strict form, M2 as it stands above. Found by the attack before
  release 1.0.0. An approval names the tip and the
  target, and the paths are computed at the merge, from the base of
  the tip and the first parent. A branch that is merged later and
  holds commits of the approved branch lifts that base: the paths at
  the merge are then others than the approver was shown, and M2 held
  only the new ones. With it a merge set paths back to an earlier
  state, the signers among them, under approvals that showed one
  other file. An approval written before a part of its branch reached the
  target no longer counts and is written again. The milder form, in
  which the paths at the merge are among the paths at the `Target`,
  lets such an approval stand where the approver was shown more than
  is merged; it is not built.

<!-- answered: maintainer, 2026-12-29 -->
- **O39. An id in upper case.** Answer: as proposed and built: a commit on
  the line, or a tip, that names its tree or a parent in upper case
  is read as Git reads it and is invalid (L6), so a repair above it
  makes the line valid again. Found by the attack before release
  1.1.0: `verify` took such a commit for no commit and ended without
  a verdict, also above a repair, so one push kept a line without a
  verdict until the target was set back. The other way, to read it
  as a commit like any other, makes a merge valid that a reader
  which knows only lower case cannot follow.

The choices below belong to the root with parents (ADR-0007, the
plan after 1.0.0, B). The maintainer answered O33 first and the
others after they were built and attacked; sections 1 to 8 say what
`verify` does with them.

<!-- answered: maintainer, 2026-12-29 -->
- **O33. Which commit is the root.** Answer: the lowest commit of
  the line whose configuration is accepted (P5, P7), as `ROADMAP.md`
  words it, with at most one parent. The reason: a rule file that
  was made wrongly needs a simple way out, and with this form a
  commit with a corrected configuration above it is the root. The
  form proposed first, the lowest commit whose tree holds an entry
  at `.synapse/rules.toml`, made such a commit an invalid root for
  good, and the project had to cut its history.
  The maintainer confirmed the format that comes with it on
  2026-12-29, after the attack on what was built: the number of
  `synapse = 1` is the format, a higher one stands in the first line
  in the one form of P5 and ends the run below the root (L2), and no
  synapse accepts a higher number that is stated another way. The
  other way, to end the run for every rule file that reads as TOML
  with a higher number, was not taken: only the first line states
  the format.
  What the attack showed of an adoption stays as it is for 1.2.0: an
  earlier commit of the line with an accepted configuration is the
  root, and one with a rule file of a higher format, or with a tree
  that Git's strict checks refuse, ends every run (O35); such a
  project founds a line of its own. A change that eases it is a
  candidate for a later version and gets a plan and an attack of its
  own.
  What "accepted" depends on is the version of synapse, and the
  proposal named that as the cost: a version that cannot parse the
  true root's rule file would take a higher commit for the root, or
  find none. The maintainer's answer to it: the format is kept in
  the rule file, so that an older synapse sees that it is older and
  names the problem. That is the number `synapse = 1` (P5), the last
  paragraph of L2 and the last of P5.
  Not passed over: the lowest commit with an accepted configuration
  that has two parents, or a tree that P8 refuses. The attack showed
  a commit with a first parent below the root and the head of the
  target as its second, which the forge takes as a fast forward; to
  pass over it would make the next commit above it a root. A line
  without an accepted configuration has no root and is invalid. The
  other ways: the highest commit that is no merge: then one commit
  pushed onto the target founds the line again; any commit the
  caller names: then two people judge one line from two roots.

<!-- answered: maintainer, 2026-12-29 -->
- **O34. A named and a kept root compare.** Answer: as proposed: every run finds
  the root from the line, down to its bottom, and T3 compares it
  with the named or the kept one. A named commit above the root
  refuses the line. The cost is one lookup of a path for every
  commit below the root, in every run of `verify`, `check` and
  `approve`, and a job needs the whole history (L6). The other ways:
  to stop the walk at a named root lets a line pass that a run
  without a name refuses; to stop it at the kept root where the line
  holds it is safe, since the history below is fixed by its id, and
  is a second way to find the root.

<!-- answered: maintainer, 2026-12-29 -->
- **O35. Below the root.** Answer: as proposed: the commits of the line below
  the root are not judged by any rule. `verify` follows their first
  parents and looks for the rule file in each. A commit there that
  cannot be read in one way (L6), an object that the repository
  lacks, a tree on the way to the rule file that Git's strict
  checks refuse or that is no tree, and an entry of the configuration
  that is a directory and names no tree end the run without a verdict:
  the attack showed that another reader finds another root there. They are not listed in the report, which says how
  many there are. `--commit` and `--tag` answer "below the root" for
  one of them, with the exit status of "not on the line" (5). The
  other way, a status of its own, gives a sixth number for a case
  that a caller treats alike.

<!-- answered: maintainer, 2026-12-29 -->
- **O36. The target of an approval and the base of a change.**
  Answer: as proposed: M1 also asks that the `Target` is the root or above it.
  The base of a change (P1) may lie below the root, so a branch cut
  before the adoption merges without a rebase where M3 holds. The
  other way, a base at or above the root, makes every open branch
  of an adopting project a rebase, which is the cut in small.

<!-- answered: maintainer, 2026-12-29 -->
- **O37. `init` above a history.** Answer: as proposed: `init` writes the root
  as a commit with the head of the branch as its one parent and that
  head's tree with the two files. It moves no branch aside, and the
  option `--earlier` goes. It refuses where the line has a root
  already, at the head or below it, found as the judge finds it, and
  where the judge would give no verdict. A rule file that is not
  accepted does not stop it where the head no longer holds it (O33).
  The other way, to keep the founding of a new line as an option,
  keeps two ways to found; a person who wants the cut makes an
  orphan branch with Git first.

<!-- answered: maintainer, 2026-12-29 -->
- **O38. Versions.** Answer: as proposed: the root with parents is release
  1.2.0, with no option that switches it on: a line that 1.1.0
  found valid gets the same verdicts, and a line with such a root is
  invalid for 1.1.0, never valid. The statement of an approval and
  its version line (`synapse-approval 1`) do not change.

<!-- answered: maintainer, 2026-12-29 -->
- **O40. One kept root for a clone.** Found by the attack: a project
  that adopts synapse on a second target cut before the adoption
  has two roots, and a clone keeps one (`synapse.root`). Answer, as
  proposed for 1.2.0: the limit is stated; the second target is judged with
  `--root`, and no head is kept for it (L7). The other way, a kept
  root for each target, protects such a target as the first and
  changes how T3 and L7 read and write what a clone keeps; it is a
  change of its own.

O41 to O45 are the choices of ADR-0008, a named root above a
history. They are proposals of the agent and open: nothing of them
is built, and sections 1 to 8 say what `verify` does today.

<!-- open: agent -->
- **O41. A named root ends the walk.** Proposed: a run with `--root`
  does not look below the named commit where that commit is on the
  line, has at most one parent and holds an accepted configuration;
  it is the root of the run. A named commit that could not be a
  root is refused as today. This changes O34 for that one case: a
  named commit above the root of L2 no longer refuses the line. The
  cost: whoever is told a wrong root, and names a commit that was
  pushed onto the target with one parent, gets the line judged from
  it, where today the plain push is refused and only a cut pushed
  with force passes; so the id of the root is not taken from the
  clone that is judged. The other ways: as today, and a project
  that an earlier commit blocks cuts its history; a root that says
  in its rule file that the line starts with it, which founds the
  line again by one pushed commit for every clone that keeps no
  root.
  After the attack (ADR-0008): one plain push and a misread id gave
  a line that was called valid, and `approve --root` signed over
  the attacker's root. Proposed now: `--root` compares as today,
  and a root above the root of the line counts only in a clone
  where a person recorded it with a command of its own, which shows
  what the clone leaves and asks. The smaller way: as first
  proposed, and a named run says loudly that its root stands above
  the root of the line.

<!-- open: agent -->
- **O42. The kept root ends the walk.** Proposed: where the clone
  keeps a root and the line holds it, no commit below it is read.
  O34 called this safe, since the history below a commit is fixed
  by its id, and did not take it, to have one way to find the root.
  It is needed where O41 is taken: a root that was named once stays
  the root of that clone without the name. It also ends the walk
  that D1 of `docs/plan-after-1.0.md` left. The other way: every
  run of a project with a named root names it, in every clone.
  After the attack: withdrawn for now. Commits below are read in any
  case, for the merge base of a branch cut below the root (O36);
  the walk costs 1.5 s for 100 000 commits.

<!-- open: agent -->
- **O43. A named root is kept where none is.** Proposed: a run with
  `--root` in a clone that keeps no root keeps the named one, and
  then the head (L7), and says so. Today it keeps nothing. Where a
  root is kept, nothing changes: the named root decides for the run,
  and the kept one is neither read nor changed. The other way: such
  a clone is made to keep the root by hand, with `git config`.
  After the attack: withdrawn. It made a wrongly named root stay in
  the clone.

<!-- open: agent -->
- **O44. `init --anew`.** Proposed: with the option `--anew`, `init`
  founds above a line that has a root already or that the judge
  cannot read below, writes the new configuration in the place of
  whatever the head holds, and prints the command that names the
  new root. Without need the option is a wrong use. The other
  words: `--refound`, after the re-founding of T3; no option, and
  the person writes the root by hand as `docs/founding.md` says.
  After the attack: it asks for no proof of need, takes the old
  files out of the index itself, and prints the command that
  records the root, not a run without a name.

<!-- open: agent -->
- **O45. The mode `100664` below the root.** Proposed: a tree below
  the root whose only fault for Git's strict checks is an entry of
  that mode is read as Git's ordinary checks read it, where the
  entry is not `.synapse` or a file of the configuration. It is the
  one fault that a run which was told nothing passes over. The
  other way: no exception, and a project of that age adopts with
  `init --anew` and a named root, as for every other fault.
  After the attack: Git's words do not say that a mode is the only
  fault. Proposed now: the tree passes where it passes the strict
  checks with each `100664` written as `100644`.

## 10. Rules and fixtures

Every rule but T1 and T4 has a fixture that passes (ADR-0005). A
failing fixture is a history in which `verify` names the rule: as the
reason why a commit is invalid, an approval does not count, a commit
is no approval, a commit gets no verdict or a repository is refused
`[O23]`. For L7 and T3 a fixture is a history together with what the
clone keeps, or with a run before `[O27]`. The failing fixture of L7
is the merge of O24, on an old commit of the line with the kept head
on its branch, and not a plain set-back: only this one tells a line
that holds the kept head from one that has it as an ancestor.

- **No fixture:** T1 and T4. They describe and recommend; no history
  breaks them.
- **A passing fixture only:** L3, A5, A6, A7, P1, P2, P3, P4, P6, M6,
  F1, F3, F4, I1, I3 and T2. They define a word, allow something
  or say what follows from other rules, and `verify` never names them
  as a reason. What goes against them shows as the breach of a rule
  of the third list: a change of the rule file that lacks a role
  fails M4, an approval with a removed key fails A3, a second
  approver who is missing fails F2.
- **A passing and a failing fixture:** L1, L2, L4, L5, L6, L7, A1, A2,
  A3, A4, P5, P7, P8, P9, W1, M1, M2, M3, M4, M5, F2, I2 and T3.

Not on this page: the release (Q9), the sandbox of the check command
(Q10), and the forge's settings (Q6). They do not change what counts as
a valid approval.

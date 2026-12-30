# ADR-0002: The merge, the paths of a change and the rule file

Status: approved 2026-12-27

## Context

The roles a change needs follow from its paths, and the merge commit
must hold exactly what was approved. Both need one answer to "what
does this branch change", the same for everyone who judges. Git's merge
does not give one: its result depends on settings such as rename
detection, on attribute files the branch itself can bring, and on the
version of Git.

## Decision

### The merge

synapse computes the merge itself.

- The base is the one merge base of the tip and the merge's first
  parent. More than one base is invalid, and so is a tip that is an
  ancestor of the first parent.
- The paths of a change are the entries in which the tip's tree
  differs from the base's tree, entry by entry, without rename
  detection. A path names a file, a symbolic link or a submodule,
  never a directory.
- If the first parent changed one of these paths since the base, or a
  path above or below it, the merge is invalid.
- The tree of the merge is the first parent's tree with the entries of
  the change put in place.

### The rule file

`.synapse/rules.toml` holds the version of its format (`synapse = 1`),
the check as a program with arguments that no shell reads, the roles
with their holders, the roles of a path that no rule matches
(`default`), and rules of path patterns to roles. Every rule
that matches a path adds its roles; no rule takes a role away.

A pattern is split at `/` into segments. `*` matches inside one
segment, `**` stands for no segment or several. There is no leading
`/`, no negation and no character class; patterns are compared byte
for byte.

The file is read strictly: an unknown key, an unknown version, an
empty list, a role that is not defined or a holder who is not in the
signers refuses the whole file.

### A path without a rule

A path that no rule matches needs the roles of `default`, which every
rule file names. So no path is without a role: a new directory is
never a gap, and a repair can always be approved. `default` adds
nothing to a path that a rule matches.

### Changing the configuration

A change of the rule file or of the signers needs every role the
judging configuration names. The rule is built into synapse and cannot
be configured. synapse does not tell kinds of such changes apart:
dropping a path rule takes a role's say as surely as changing its
holders.

## Consequences

- A slip of the pen in the rule file refuses it; it never gives a
  rule without roles.
- A later line of the file cannot undo an earlier one, as it can
  where the last match wins. "This role alone approves that
  directory" is a rule for that directory; a rule for `**` would add
  its roles there as well, which is why `default` is a key of its own
  and not such a rule.
- No role can widen itself or silence another without all roles, and
  in a team never one person alone.
- A small change of the configuration, such as a new colleague or a
  new path rule, needs every role too.
- A role whose only holder cannot be reached blocks every change of
  the configuration, also the one that would replace them. Every role
  needs a second holder or a backup key.

- The verdict does not depend on Git's version, settings or
  attributes, and needs no merge library.
- A branch that changed a file the target changed too is brought up to
  date first and approved again, also where the changes are in
  different lines.
- Where no path was changed on both sides, the merge button of a forge
  gives exactly this tree.
- A change that was merged and reverted cannot come back with its old
  approvals.

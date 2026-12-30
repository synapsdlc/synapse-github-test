# ADR-0003: Keys, the trust root, revocation and repair

Status: approved 2026-12-27

## Context

The guarantee rests on the question "whose key is this". The signers
file answers it, in the format of OpenSSH, which Git reads too. That
format can say more than the guarantee bears: a pattern, a list of
principals or a certificate authority lets one key speak for other
people, and a date of validity makes the verdict depend on a clock.

## Decision

### The signers

The signers are a strict part of OpenSSH's format:

- each line holds one literal principal and one key; no pattern, no
  negation, no list, no quotes, no white space in a principal;
- the only option is `namespaces`; a certificate authority and dates
  of validity are refused;
- a key stands under one principal only; a person may have several
  keys, one line each;
- principals are compared byte for byte.

Signers outside this part are refused, and a merge that brings them is
invalid.

### Revoking a key

A key is revoked by removing its line from the signers, a change of
the configuration that every role approves. From that merge on the key
counts for nothing. Merges below it stay valid. There is no file of
revoked keys and no date from which a key counts as stolen.

### Knowing the root

A history with another root and its own signers is valid in itself.
`verify` therefore judges against a root it was told: named with
`--root`, or kept in the clone's Git configuration at the first run
and compared at every later one. Without either it answers "root not
pinned", with an exit status of its own.

### Knowing the head

A merge on an old commit of the line is valid in itself and leaves
out the merges above that commit, also one that removed a key.
`verify` therefore keeps the highest valid commit it judged in the
clone's Git configuration and refuses a line that does not hold it.

### Repairing the line

After an invalid commit on the line, a repair makes the line
valid again. It is judged by the configuration of the last valid
commit. It needs the roles of its own paths and of every path that
differs between the last valid commit and its first parent, and each
of its approvals names that first parent as target.

## Consequences

- The first run in a clone trusts the root it finds, as SSH trusts a
  host at the first connection. A project publishes the id of its root
  so that people can compare it with a second source.
- A clone that is made anew for every run, as in CI, keeps nothing.
  `verify` over the whole line names the root there, from outside the
  history. `check` on a pull request judges against the target as the
  forge holds it and needs no root.
- A file in the target that names the root proves nothing: it says
  what `verify` finds by itself, and a re-founded line brings its own.
  In a README it helps people to compare.
- People who repair state in their signature the exact state they
  accept or take back; an approval written earlier repairs nothing.
- The invalid commits stay in the history and are reported. Nothing
  is pushed by force, but where a commit on a foreign first parent
  left a line that no repair can make valid (section 7).

- A verdict of `verify` never changes afterwards by anything in the
  repository: what was valid yesterday is valid tomorrow. Outside it
  are the version of Git, whose strict checks A1 and P8 use, and the
  root and the head that a clone keeps: they decide whether a line is
  refused, never whether a commit on it is valid.
- What a stolen key approved before its removal stays merged and
  valid; people undo it with a normal change. `verify` lists the
  merges a key took part in, to help with that.
- `verify` proves that a line is valid, not that it is the current
  one. A line that forks below the removal of a key still accepts it;
  the kept head refuses it only in a clone that judged the line
  before, and only where the fork lies below that head.

- A key speaks for exactly one person, and every key that counts is
  written in the file.
- A key never ends by itself; it ends when its line is removed.
- The file stays one that OpenSSH and Git read.
- Teams that work with SSH certificates enter a key per person.
  Certificates are a matter of stage 3, with the identity provider.
- Two principals of one human being cannot be told apart; they are
  visible in the file, and entering them needs the approvals of a
  change of the configuration.

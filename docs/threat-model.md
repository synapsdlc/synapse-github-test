# Threat model

Status: approved 2026-12-27

What the guarantee holds against, and what it does not. The rules are
in `docs/rules.md`; the letters in brackets name them. A second model
attacks the rules by experiment (Q13); what stays open is named here.

## Who attacks

- **An author without a role**, a person or an agent, with the right
  to push branches.
- **A holder of a role** who wants a change in without the others.
- **A thief of a key.**
- **An administrator of the forge**, or whoever can push past its
  protection.
- **An operator of a mirror**, who serves a history of their own.

## Forging an approval

| Attack | Answer |
|---|---|
| Get a person's Git signature on a commit by an amend, a rebase, a merge | A Git signature counts for nothing; an approval is signed in a namespace of its own (A3, F4) |
| Hide content in an approval commit, or in a field of its signature | The whole commit is fixed, and so are the fields of the signature (A1, A2) |
| Let one key speak for another person through a pattern, a list or a certificate authority | The signers are a strict part of the format (P7) |
| Point the rule file at another file by a symbolic link | The configuration is read from Git's objects as regular files |
| Let the branch choose its own rules, check or merge | The target's configuration judges; synapse computes the merge (L3, M3, M5) |
| Give oneself a role | A change of the configuration needs every role, and in a team two people (P4, F2) |

<!-- answered: maintainer, 2026-12-27 -->
## Through the check

`synapse approve` runs the check on the merge result, so code of the
branch runs on the approver's machine before the approver signs.

| Attack | Answer |
|---|---|
| Code of the branch asks the approver's `ssh-agent` for a signature in the namespace of approvals | `approve` runs the check without the socket of the agent in its environment, and in a sandbox by default (Q10). A key with a touch signs nothing the person did not start |
| The branch changes the limits of its own check, such as the settings file of the sandbox that the check command names | `approve` reads every word of the command as a path and gives the check each one that leads below `.synapse/`, in any spelling and after the `=` of an option, as the target holds that file, written outside the merge result (`docs/approve.md`). A change of such a file takes effect once it is merged |
| A branch leaves a file behind that makes the check of a later branch pass | `approve` runs every check in a new directory that holds the merge result and nothing else, and removes it afterwards |
| The check writes to the terminal so that the person sees another change than the one they sign | `approve` passes the output of the check on without the bytes that steer a terminal, and shows what is approved once more after the check |
| The branch changes what the check runs, such as a `Makefile`, so that it passes | Not answered by a rule: the command is the target's (M5), the files it runs are the branch's. The people who approve read them; a project gives such files a rule of their own |

## Replaying an approval

| Attack | Answer |
|---|---|
| Use an approval for another tip, target or role | All are in the signed bytes |
| Use it in another repository | The root is in the signed bytes |
| Merge a change again after it was reverted | The tip must not be an ancestor of the target (M3) |
| Repair an invalid push with an old approval | A repair's approvals name the state they repair (I2) |

## Withholding

| Attack | Answer |
|---|---|
| Push a broken approval on top to spoil the others | An approval that does not count spoils nothing (section 5) |
| Remove an approval commit | It withdraws nothing; anyone pushes it again (A7) |
| A holder of a role stays away | Not answered by a rule. Every role needs a second holder or a backup key (T4) |
| Bring a configuration that nobody can change again | A holder without a key that signs approvals is refused (P5), and every role approves the change that brings a configuration (P4) |

## Re-anchoring

| Attack | Answer |
|---|---|
| Serve a history with another root | `verify` judges against a root it was told or kept (T3) |
| Show another history through replacement refs, grafts, a shallow clone or a commit-graph file | `verify` reads the history as it is and refuses the rest (L6) |
| Push a tag named like the target, so that the judge reads the tag | The target is a full ref name and is read exactly (section 1) |
| Push a merge on an old commit of the line, so that a removed key approves again | A clone that judged before refuses a line that leaves out a merge at or below its kept head (L7) |
| Make the judge keep another head: by a run it refuses, by two runs at once, by a setting outside the clone's own file | A refused run writes nothing, the head only moves up its line, and it is read from the repository's own file alone (L7) |
| Push past the forge onto the target | The line is invalid until a repair (L4, I2); the forge's status is no proof |
| Push a commit that leaves the root out of its line: its first parent a commit below the root, its second the head of the target, which a forge takes for a fast forward | The line then has another root or none, and a clone that keeps or names the root refuses it (T3). A clone without one trusts the root it finds, as below; a root has at most one parent (L2) |
| Hand an older `synapse` a root that it cannot read, so that it takes a higher commit for the root | A rule file states its format in its first line, and a `synapse` that does not know the format gives no verdict (L2, P5) |

## What stays open, known

- **A valid line need not be the current one.** A line that forks
  below the removal of a key, or below the start of four eyes, is
  valid in itself. `verify` on a tag asks for the line of the target
  the caller names; whether that target is the true one, the caller
  knows.
- **Such a line can reach the target without force.** A merge whose
  first parent is an old commit of the line and whose branch holds
  the present head is a fast-forward for Git. It is judged by the
  configuration of that old commit, so a key that was removed above
  it approves again, and the merges above it are off the line (L3,
  P6). A clone that judged before refuses it by its kept head (L7),
  where the old commit lies below that head; a merge on a commit at
  or above the kept head is not refused. A clone that sees the line
  for the first time cannot tell, and so cannot CI, whose clone is
  made anew, nor `check`; there only the forge prevents the push.
- **Root and head are kept in the clone.** Whoever writes the
  clone's files with the person's rights changes them, as they can
  change the objects: a program run in the clone, or a clone that
  came as files and not through Git. One history can so have two
  verdicts in two clones. A person who removes the kept head after a
  set-back trusts the line they find, as on a first run.
- **A check that cannot pass stops every change,** also the one that
  would replace it: a program that is missing, or one that always
  fails. Every role approves the change that brings a check (P4); the
  way out is an approval written by hand with `Check: pass`, which is
  the approver's word.
- **A bare check command runs the branch's code with the approver's
  rights.** It reaches their files, a key without a passphrase and an
  agent it finds by another way than the environment. The sandbox is
  the default (Q10); a bare command is the project's visible choice.
- **A1 and P8 ask Git.** The strict checks of `git fsck` belong to
  the installed Git. A later version that checks more can refuse an
  approval that an earlier one accepted (A1), or a tree, and with it
  every merge that holds the tree (P8); the documents name the
  lowest version `verify` was tested with.
- **Names that Unicode makes equal stay apart.** Two paths that
  differ only in their Unicode normal form, or in the case of letters
  outside ASCII, are two paths for the rules (P8) and can be one file
  on a file system that folds them. A rule can then match one name
  and not the other.
- **A tag's name is not judged.** `verify` judges the commit a tag
  names (L5), not whether the name matches the version the commit
  states. The project's CI compares them (`docs/releasing.md`).
- **An approval has no age.** An approved change that was dropped
  stays mergeable until the target changes one of its paths (A7).
- **The target moves under an approval.** It can change outside the
  paths of an approved change in a way that changes what the change
  means; the check ran on another state. The paths themselves do
  not change under it: an approval whose change has another base at
  the merge does not count (M2).
- **An approval counts on every line that holds its target:** a fork
  with the same signers, a release branch cut above the target,
  projects cloned from one root.
- **`Check: pass` is a person's word.** It says that `synapse approve`
  ran the check on their machine; nothing proves it.
- **A stolen key approves until its line is removed,** and what it
  approved before stays valid (P6).
- **Two principals of one human being** pass four eyes alone. They are
  visible in the signers.
- **The first run trusts the root it finds,** as SSH trusts a host at
  the first connection.
- **An administrator of the forge** can switch off the protection.
  Then the forge prevents nothing; `verify` in a clone still shows
  every merge that came in without approval.
- **A compromised machine of an approver** signs what the attacker
  shows. A key with a touch narrows this; no rule closes it.

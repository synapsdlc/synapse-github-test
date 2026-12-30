# PDR-0004: `approve`

Status: approved 2026-12-27

## Context

A person must be able to approve in one step, see exactly what they
approve, and not be tricked into a signature they did not intend.

## Decision

`synapse approve <branch>` computes the roles the change needs, runs
the configured check on the merge result, shows the tip, the target,
the paths, the roles and the result of the check, and after the
person's confirmation writes the approval commit onto the branch. The
person pushes them.

- It signs with the person's own SSH key, in the namespace of
  approvals, and never with a key of an agent or a machine.
- It writes the commit without running a hook.
- It runs the check without the socket of `ssh-agent` in its
  environment, so that code of the branch cannot ask the agent for a
  signature.
- It names the roles the change needs and the person holds, and says
  which roles are still missing afterwards.
- Where the person holds none of the needed roles and four eyes is
  still missing, it writes an approval with the roles the person
  holds (F2), and says that it counts for four eyes only. Where the
  person holds no role at all, or nothing is missing that they could
  give, it refuses.

## Done when

A person approves a branch with one command, and `verify` accepts the
merge of that branch made with plain Git.

## Consequences

- From this point on the project approves its own changes with
  `approve`; PDR-0002 ends.
- The check runs on the approver's machine; `Check: pass` is the
  approver's word, not a proof.

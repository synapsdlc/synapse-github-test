# `synapse check`

`synapse check` answers before the merge: would this branch, merged
into the target now, be valid (PDR-0006)? It names what is missing.

```
synapse check [options] <branch>
```

The branch is a branch of the clone by its name, a full ref name
below `refs/heads/` or `refs/remotes/`, such as
`refs/remotes/origin/topic`, or the full id of a commit. A branch
whose name is a full id is taken as the commit.

| Option | What it does |
|---|---|
| `-C <dir>` | judges in the repository in `<dir>` |
| `--target <ref>` | the target as a full ref name; `refs/heads/main` where not named |
| `--root <id>` | refuses a line that does not stand on this root (T3) |
| `--tree <id>` | the tree that the merge commit is to hold, by its full id; where it is not the tree of the presumed merge, the merge would be invalid (M3). The hook names it |
| `--json` | writes the answer as JSON |

## What it does

It has Git make the merge of the branch into the head of the target
as a commit on no ref, the presumed merge, and the judge of `verify`
judges the line with it as the head. So it says of the merge what
`verify` will say once the merge is made with `git merge --no-ff`.

It names

- the target and its head, the root the line stands on, the tip and
  the paths of the change; a path that the merge result holds as a
  symbolic link is named as one, with what it points to, and a
  submodule as one, as `approve` names them;
- the roles the paths need, and whether four eyes is required;
- every approval on the branch, and for one that does not count the
  rule that stops it: a stale target is M2, a role the person does
  not hold A4, a key the signers do not hold A3;
- what is missing and approvals can give: roles (M4), a passing
  check (M5), four eyes (F2);
- what the rules refuse whoever approves, such as a path that the
  target changed as well (M3);
- as the line `note`, a tip that claims to be an approval and is
  none (A1 or A2), as `approve` shows it. Such a commit is itself
  the tip and makes no merge invalid, so it is not under `refused`;
- as the line `note` as well, by W1, an approval that lies below a
  tip which nobody approved: a commit was added after the approval,
  and what stands above an approval is not approved. Approve the
  tip;
- where the target stands above invalid commits, that the merge is a
  repair and what entered without approval (I2).

A branch that does not merge without a conflict gets the verdict
"does not merge" and the paths in conflict.

`check` runs no code of the branch: not the check of the rule file,
no hook, and no merge driver that the clone's configuration names:
the presumed merge is made from the objects alone. It
writes no ref and keeps neither root nor head (L7). The presumed
merge stays behind as an object that no ref names.

## The root

`check` names the root the line stands on and asks for none
(PDR-0006): in a job of the forge the protected target is what the
forge keeps from change, and `check` says nothing about whether that
target is the true one. Where a root is named with `--root` or kept
in the clone, `check` holds the line to it as `verify` does. On a
line without a root it names none, and says under `refused`, after
L4, why the line has none (L2).

## The exit status

| Status | Verdict |
|---|---|
| 0 | the merge would be valid |
| 1 | it would be invalid, or the branch does not merge; also a repository that L6 refuses, such as a shallow clone, and a line whose root is invalid (L4): for these two no merge was judged, and the verdict is `refused` |
| 2 | the command could not judge: no repository, no such ref, wrong use; a wrong use names its reason before the usage and again after it |
| 3 | refused by the kept root or the kept head (T3, L7), or by `--root`: no merge was judged, and the verdict is `refused` |

A status of 0 is no approval and counts for nothing in `verify`.

## The JSON answer

The answer holds `target`, `at` (the head of the target), `root`,
`branch`, `head`, `tree` (the tree of the presumed merge, which a
merge commit has to hold), `verdict` (`would be valid`, `would be invalid`,
`does not merge`, or `refused` where the line is refused or its root
is invalid and no merge was judged), `conflicts`, `tip`, `judged_by`, `paths`,
`kinds` (for each path of the change that is a symbolic link or a
submodule its `path`, its `kind`, `symbolic link` or `submodule`,
and for a link `to`, what it points to; left out where there is none),
`repair`, `entered`, `needs`, `four_eyes`, `approvals` (as in the
report of `verify`), `note`, `missing` and `refused`. `note` holds
the `rule` and the `text` of a tip that claims to be an approval and
is none, or of an approval below a tip that nobody approved (W1),
and is left out where there is neither. `refused`
holds only what makes the merge invalid whoever approves.

## The hook

`contrib/pre-merge-commit` is a hook for Git that runs `check`
before a merge commit is made and refuses the merge where the
status is not 0. Install it in a clone, with `synapse` in your
`PATH`:

```sh
cp contrib/pre-merge-commit .git/hooks/pre-merge-commit
chmod +x .git/hooks/pre-merge-commit
```

The target is the branch that `HEAD` names, and the commit that is
merged is the one Git names to the hook. `check` judges the merge
that synapse computes; the hook names it the tree that Git is about
to commit, with `--tree`, and where the two differ the merge is
refused. So a merge with `-s ours` or `-X theirs`, which `verify`
would find invalid (M3), does not pass. Where the merge is valid the
hook says nothing; where `synapse` is not found in the `PATH` it
refuses and says so. After a refusal Git says
"use 'git commit' to complete the merge"; give the merge up with
`git merge --abort` instead, and merge again once the branch is
approved.

The hook is a comfort and no part of the guarantee. It does not run
where you merge with `git merge --no-verify`, where the merge goes
forward without a commit, where `git commit` ends a merge after a
conflict or after a refusal of the hook, or where the clone's
`core.hooksPath` names another directory for hooks, as some tools
set it. `verify` finds each of
these merges, and the job of the forge judges the line whatever a
clone did.

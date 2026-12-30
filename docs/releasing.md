# Releasing

synapse knows no release. A release is an approved change like any
other: the change of one file that states the version. What follows
from that, a project sets up itself, in the steps below. The rules
are `docs/rules.md`; the numbers in brackets name them.

## 1. Name the version file and its role

Choose one file that holds the version and nothing else, such as
`VERSION` with the one line `1.2.3`. Give it a role in the rule file.
Add the role to the table `[roles]` that the file has:

```toml
release = ["alice@example.org"]
```

A holder stands in the signers already, or is added to them in the
same change (P5). Once the rule file names two or more people with
roles, every change needs the approvals of two of them (F1, F2).

and add a rule at the end of the file:

```toml
[[rule]]
paths = ["VERSION"]
roles = ["release"]
```

This is a change of the rule file, so every role approves it (P4).
From then on a change of `VERSION` needs the role `release`. The
roles of `default` are not added to it, because a rule matches the
path (P3); name them in the rule if they are to approve a release as
well.

## 2. Release by a change of the version file

A release is a branch that changes the version file, approved by the
holders of the release role and merged like every change (`docs/rules.md`, section 5).
The merge on the target is the released state. Nothing else makes a
release: no tag and no build without that merge.

## 3. Let CI set the tag

The tag follows the merge; it does not make the release. A job in CI
sets it on the merge commit, and only after it has checked three
things:

- the commit is on the line of the target and valid: `synapse verify
  --root <root> --commit <id> refs/heads/main` judges a commit by the
  line (L5), and `--tag refs/tags/<tag>` a tag (`docs/verify.md`);
- the version file in that commit holds exactly the name of the tag
  without its prefix: for `v1.2.3` the file holds `1.2.3`;
- no tag of that name exists.

synapse does not compare the tag's name with the file. That is one
comparison in the job:

```
test "v$(git show "$commit:VERSION")" = "$tag"
```

`.forgejo/workflows/synapse-tag.yml` of this repository is such a
job. It runs after every push to `main`, does nothing where the push
did not change `VERSION`, and pushes the tag with the token of the
job; it needs no other credential on Forgejo. It was tried on a
Forgejo 15.0.13 in a throwaway repository on 2026-12-28: it tagged
the merge that brought `VERSION`, left a merge of another file
alone, and failed on a file that held no version. The line that
names its image by a digest is newer and has not run there. It pushes the
commit as `<id>^{commit}`: Forgejo takes a tag whose name is a full
id, and Git would push that tag in place of the commit.

Protect tags on the forge, so that only the job sets them. A tag that
a person pushes onto a valid commit is as valid for `verify` as the
job's.

## 4. Check a release you received

- `synapse verify --root <root> --tag refs/tags/v1.2.3
  refs/remotes/origin/main` says whether the commit the tag names is
  on the line and valid, and names the root it stands on (L5, T3).
- Compare the name and the file yourself:

  ```
  git show v1.2.3:VERSION
  ```

`verify` proves that the tagged commit is a valid commit of the
line; its report names the commit, not the tag. That the release
role approved this version follows only together with the
comparison above: the commit changed `VERSION` to the name of the
tag, and that change needs the role. It does not prove that an artefact was built from it; that is
the task of the project's own build and its provenance.

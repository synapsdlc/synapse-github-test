<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/synapsdlc-logo-dark.png">
  <img src="assets/synapsdlc-logo.png" alt="synapSDLC – Intelligent Software Lifecycle" width="420">
</picture>

# synapSDLC

synapSDLC lets AI agents build software without people losing control
or traceability. Its tool, `synapse`, guarantees one thing: a change
reaches the target only with the signatures of people who hold the
roles its paths need, and anyone can check that from a clone.

The words of this page, as `docs/glossary.md` and `docs/rules.md`
define them: the **target** is the protected branch, such as `main`.
Its **line** is the chain of first parents from its head down, the
commits that were the head of the target one after the other. A
**principal** is the name a person approves under, such as a mail
address; the keys under one principal are one person. **Four eyes**
means that the approvals of a change come from at least two people;
it applies as soon as the rules name two people with roles.

## Why

- The settings of a forge, such as branch protection, live in the
  forge: whoever administers it changes them, and a clone cannot
  show afterwards that they held. An approval of `synapse` is a
  commit in the repository; `synapse verify` judges every merge of
  the line from a clone, offline.
- A signature of Git on a commit says who made it, not that a person
  meant to approve a change: Git makes one on a rebase as well. An
  approval is signed over the exact change, its target and the roles
  it covers, after the person was shown them and typed `yes`, or
  said so beforehand with the option `--yes`.
- An agent holds no key. It prepares a branch, and a person approves.
  This repository is built that way, under its own rules
  (`CONTRIBUTING.md`, `AGENTS.md`).

What it costs: every change reaches the target as a merge commit,
never squashed, rebased or fast-forwarded; you approve with an SSH
key in `ssh-agent`, and whoever loses the only key of a role founds
the line anew (`docs/keys.md`). A project with a history
adopts it with one commit, the root, and keeps every id: what lies
below the root is not judged (`docs/init.md`).

## Quickstart

`synapse` is built and tried on Linux. macOS is supported and has
not been tried: a report of what `go test ./...` says there is
welcome, and `docs/troubleshooting.md` names what is known to
differ. On Windows it is supported in WSL only.

`synapse` needs Git 2.40 or later, OpenSSH and Go 1.25 or later, and
for the check the sandbox `srt`. That is Anthropic's sandbox
runtime, the npm package `@anthropic-ai/sandbox-runtime`; without
it, run `init` with `--sandbox podman` or with `--no-sandbox`
(`docs/init.md`). The module path is
not served yet, so `go install` cannot find `synapse` by its name.
Build it from a clone of the repository:

```
git clone <address of the repository> synapsdlc
cd synapsdlc && git switch --detach v1.4.0 && go install ./cmd/synapse
```

Make the key you approve with, give it a passphrase and put it into
`ssh-agent`; `approve` signs through the agent and cannot ask for the
passphrase itself (`docs/keys.md` says more about keys and a backup):

```
ssh-keygen -t ed25519 -f ~/.ssh/id_approval
ssh-add ~/.ssh/id_approval
```

Then found a line, and bring a first change onto it. What follows
`--` is the check, the command that tests your project; `approve`
runs it before it signs. The check of this example is `make check`;
the first change brings its `Makefile`:

```sh
git init -b main demo
cd demo
synapse init --principal you@example.org --key ~/.ssh/id_approval -- make check
synapse verify refs/heads/main

git switch -c first
printf 'check:\n\t@echo checked\n' > Makefile
git add Makefile
git commit -m 'Add the check'
git switch main

synapse approve --key ~/.ssh/id_approval.pub first \
  && git merge --no-ff -m 'Merge first' first \
  && synapse verify refs/heads/main
```

The last three commands are joined on purpose: Git merges a branch
without an approval too, and `verify` then names the merge invalid.

`init` prints the id of the root; write it into your README. The
first `verify` keeps it in the clone. It says "four eyes was not
required" of each merge, since this line has one person. `approve` shows what you
approve, runs the check on the merge result and signs after you
typed `yes`. From here every change reaches `main` this way, and
`verify` says so from any clone. `docs/quickstart.md` takes the
same way step by step.

## Status

Released: 1.4.0 (`CHANGELOG.md`). `synapse verify` judges the line of a target from a
clone (`docs/verify.md`), `synapse approve` writes a person's
approval of a branch (`docs/approve.md`), `synapse init` founds the
line of a project (`docs/init.md`), and `synapse check` says before
the merge what a branch still lacks (`docs/check.md`). It works for
a single developer and for a project on a Forgejo, whose settings
were tried there (`docs/forge.md`). The CI jobs in `ci` have not run
on a forge as they stand: the one for GitHub ran with `synapse`
built from a commit, the one for GitLab not at all (`docs/ci.md`). This repository is judged by jobs of its own
(`.forgejo/workflows`, `CONTRIBUTING.md`).

The line of this repository is founded on the root
`30fb20d9e9f1e63e67ef72a04d730cc638db3260` (`docs/founding.md`).
Let `verify` hold the line of your clone to it:

```
synapse verify --root 30fb20d9e9f1e63e67ef72a04d730cc638db3260 refs/heads/main
```

## Where to read on

| You want to | Read |
|---|---|
| protect a repository, step by step | `docs/quickstart.md`, then `docs/keys.md` |
| know what exactly is guaranteed, and against whom | `docs/rules.md`, `docs/threat-model.md` |
| set up a forge and its CI job | `docs/forge.md`, `docs/ci.md` |
| understand a refusal | `docs/troubleshooting.md` |
| contribute | `CONTRIBUTING.md` |
| have the forge ask the people of a role for a review, hand a verdict to a tool that reads attestations, or know whether a tag is the newest | the repository `synapsdlc-tools`: `synapse-codeowners`, `synapse-export`, `synapse-fresh` |

`docs/README.md` lists every document. Apache-2.0 (`LICENSE`,
`NOTICE`).

## Next

`docs/plan-after-1.0.md`: release 1.5.0 is to ease the adoption by
a project with a history (ADR-0008, proposed and not answered).
`docs/publication.md` says what the publication, release 2.0.0,
needs. `ROADMAP.md` holds the whole way.

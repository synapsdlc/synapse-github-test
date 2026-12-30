# Quickstart

From nothing to a repository in which a change reaches `main` only
with your signature, and anyone can check that from a clone. It
takes a few minutes and needs no forge.

## What you need

- Linux, macOS or, on Windows, WSL. Linux is where `synapse` is
  built and tried; macOS is supported and has not been tried.
- Git 2.40 or later, OpenSSH and Go 1.25 or later; `make` for the
  check of this example.
- The sandbox `srt`, in which the check of a change runs. It is
  Anthropic's sandbox runtime, the npm package
  `@anthropic-ai/sandbox-runtime`. Without it, found with
  `--sandbox podman --image <image>` or with `--no-sandbox`
  (`docs/init.md`). `init` writes its settings into the root as
  `.synapse/sandbox.json`: the check reads and writes the merge
  result, reads nothing else of your home directory and reaches no
  network (`docs/init.md`, "The check and its sandbox").

## 1. Install `synapse`

The module path `javafreedom.org/synapsdlc` is not served yet, so
`go install` cannot find `synapse` by its name. Build it from a
clone of the repository, at the tag of the release:

```
git clone <address of the repository> synapsdlc
cd synapsdlc && git switch --detach v1.4.0 && go install ./cmd/synapse
```

The program is then in `$(go env GOPATH)/bin`; have that directory
in your `PATH`.

## 2. Make your key

An approval is signed with an SSH key of your own. Give it a
passphrase, and put it into `ssh-agent` so that you type the
passphrase once:

```
ssh-keygen -t ed25519 -f ~/.ssh/id_approval
ssh-add ~/.ssh/id_approval
```

Make a backup key before you rely on the line (`docs/keys.md`).

## 3. Found the line

```
git init -b main demo
cd demo
synapse init --principal you@example.org --key ~/.ssh/id_approval -- make check
synapse verify refs/heads/main
```

`init` writes `.synapse/rules.toml` and `.synapse/allowed_signers`
and the root, the commit that brings them and the settings of
the sandbox. It prints
the id of the root: write it into your README. The first `verify`
keeps the root in your clone; `approve` needs that.

In a repository with a history, `init` writes the root as one commit
on your branch: no commit changes, and what lies below the root is
not judged (`docs/init.md`).

## 4. Bring a change onto the line

A change is a branch. Here it brings the `Makefile` that the check
names:

```
git switch -c first
printf 'check:\n\t@echo checked\n' > Makefile
git add Makefile
git commit -m 'Add the check'
git switch main

synapse approve --key ~/.ssh/id_approval.pub first \
  && git merge --no-ff -m 'Merge first' first \
  && synapse verify refs/heads/main
```

`approve` shows what you approve, runs the check on the merge result
and signs after you typed `yes`. The approval is a commit on the
branch. Join the commands with `&&`: Git itself merges a branch
without an approval too, and `verify` then names the merge invalid.

## 5. What you have now

- Every commit on `main` above the root is a merge, and `verify`
  says for each whether the people its paths need approved it.
- Anyone with a clone and the id of the root gets the same answer:

  ```
  synapse verify --root <id of the root> refs/remotes/origin/main
  ```

- A commit on a branch stays free: commit, rebase and amend as you
  like until you approve. After the approval the tip must not move.

## Next

- An agent writes the branch, you approve it: the agent gets no key
  (`docs/threat-model.md`).
- More people and roles for paths: `docs/rules.md`, section 4. Once
  the rule file names two or more people with roles, every change
  needs the approvals of two of them (four eyes, section 6);
  `docs/keys.md` has the steps that add a person.
- A forge that holds a pull request back until it is approved:
  `docs/forge.md`.
- Before the merge, what a branch still lacks: `docs/check.md`.
- A release as an approved change: `docs/releasing.md`.
- When something refuses: `docs/troubleshooting.md`.

# Glossary

Status: approved 2026-12-27

The one list of the project's words. Documents, code and tests use
these words and no others for the same thing. A term that is part of
the rules is defined in `docs/rules.md` and only pointed at here, so
that it has one definition; every other term is defined here. A new
term enters this list in the change that needs it.

## Terms of the rules

| Term | Defined in `docs/rules.md` |
|---|---|
| Target, line | section 1 |
| Root, trust root, below the root | section 1, L2, T1 |
| Format (of the configuration) | P5 |
| Merge | section 1 |
| Approval, approval commit | section 1, section 3 |
| Tip | section 1, W1 |
| Kept head | L7 |
| Rule file, signers | section 1, section 4 |
| Configuration | section 1 |
| Judging configuration, last valid commit | L3 |
| Person, principal | section 1 |
| Valid, invalid (of a commit on the line) | L1, L4, section 5, I2, I3 |
| Role, role name, holder | section 3, section 4 |
| Rule, pattern, `default` | section 4, P3, P9 |
| Base, paths of a change, leaf | P1 |
| Merge result | M3 |
| An approval counts | section 5 |
| Check (the command a project names), `pass`, `none` | section 4, M5 |
| Four eyes | section 6 |
| Repair | I2 |
| Handover of trust | T2 |
| Re-founding | T3 |

## Other terms

- **Guarantee:** the one statement synapse makes, in PDR-0001.
- **Change:** what a branch brings to the target, from its base to its
  tip.
- **Approver:** the person an approval names in `Approver`.
- **Accepted:** said of a configuration that neither P5 nor P7
  refuses. The lowest commit of a line with an accepted configuration
  is its root (L2).
- **Judge:** the code that decides from a history whether a line is
  valid. `synapse verify` runs it.
- **Verdict:** what a run of the judge answers: valid, invalid,
  refused, root not pinned, not on the line or below the root, in
  `docs/verify.md`.
  Of `synapse check`: would be valid, would be invalid, does not
  merge or refused, in `docs/check.md`.
- **Kind of a path:** what the merge result holds at a path of the
  change where it is no plain file: a symbolic link or a submodule.
  `approve` and `check` name it.
- **Report:** the verdict with the judgement of every commit on the
  line, as `synapse verify` writes it.
- **Kept root:** the root a clone keeps in its own Git configuration
  (T3), as it keeps the kept head.
- **Core, port, adapter:** the three kinds of packages, in ADR-0006.
- **Command:** one of `synapse verify`, `approve`, `init` and `check`.
  `synapse check` judges a branch before its merge (PDR-0006); it is
  not the check a project names in its rule file.
- **Security path:** a file that a tool runs or loads, such as the
  configuration, `AGENTS.md` and the CI jobs, and the version file,
  whose change is a release. `AGENTS.md` lists them.
- **Forge:** the server that holds a project's repository and its
  pull requests, such as Forgejo, GitHub or GitLab (`docs/forge.md`).
- **Found, founding:** to give a line its root, with `synapse init`
  or by hand (`docs/founding.md`). A re-founding is T3.
- **Sandbox:** the program in which the check runs, so that code of
  a branch reaches as little of the approver's machine as the
  project allows: `srt` or podman (`docs/init.md`).
- **Hook:** `contrib/pre-merge-commit`, which runs `synapse check`
  before Git makes a merge commit; a comfort and no part of the
  guarantee (`docs/check.md`). "A hook of the clone" is any other
  hook of Git; `synapse` runs none of them.
- **Comfort:** what helps a person and proves nothing: the hook,
  the status of the forge, the tools. `verify` counts none of it.
- **Tools:** the programs of the repository `synapsdlc-tools`
  around the core, none of which judges.
- **Planning branch:** a branch that holds only the plan of a
  change and is merged before the change is built (`AGENTS.md`).
- **Stage:** one of the numbered steps of `ROADMAP.md`.
- **Fixture:** a history built by a test to prove one rule, in
  ADR-0005.
- **Harness:** the program that runs an agent, such as Claude Code.
- **Presumed merge:** the merge of a branch into the target as it
  would be made now, which `synapse approve` and `synapse check`
  judge before it exists (PDR-0004, PDR-0006).
- **Release, version file, release role:** a release is an approved
  change of the version file, the one file that states the version;
  the release role is the role that file needs. All three are in
  `docs/releasing.md`.
- **Increment:** one branch of the plan, approved and merged as one
  change, in `docs/plan.md`.
- **PDR, ADR:** a product decision record, and the record of a
  technical choice that is hard to reverse, in `docs/pdr/README.md`.
- **Maintainer:** the person who holds the role `maintainer` of this
  repository.

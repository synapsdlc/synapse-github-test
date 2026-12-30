# Roadmap of synapSDLC

The decisions of section 0 are the maintainer's, made on 2026-12-26.
The maintainer approved the milestones M0 to M5 on 2026-12-27. It
follows the vision (`VISION.md`).

## What release 1.0.0 covers of the vision

Release 1.0.0 brings the core of stages 1 and 2 of the vision: the
guarantee, with `verify`, `approve`, `init` and `check`, the CI job
and the guide to the forge. A single developer and a project on a
forge can protect a repository with it. What these two stages name
beyond the core, the reference workflow with its skills, the local
console and a second harness, follows after 1.0.0, outside the core.
Stages 3 and 4 are not begun.

## 0. Decided before the first line of code

Decided by the maintainer on 2026-12-26.

| # | Topic | Decision |
|---|---|---|
| Q1 | One mechanism | Solo and team use the same mechanism: an approval is always a commit on the branch, the merge proves nothing. |
| Q2 | The form of an approval | An empty commit whose message has the trailers `Approves`, `Target`, `Role`, `Check`, `Approver` and one detached SSH signature, made by `synapse approve` in the namespace `synapse-approval` over a fixed byte string built from those fields. The commit's own Git signature counts for nothing: a plain Git signature on such a commit can be obtained from a person without their intent (amend, rebase, cherry-pick, merge of a tag), as a second reviewer showed by experiment. `synapse approve` writes the commit with `git commit-tree`, so no hook runs. An approval cannot be withdrawn; it ends when the target changes one of the paths of its change, or when its key or one of its roles is taken away. |
| Q3 | The judge's rules | (a) An approval commit has exactly one parent, its tree equals that parent's tree, and it passes a strict fsck. (b) The judge walks down from the second parent of the merge; every commit in the form of an approval is taken as one, the first commit in another form is the tip; an approval that is invalid or names another tip does not count and spoils no other; the merged tree and the paths are computed from the tip. (c) `Target` names a commit on the first-parent line of the merge's first parent, the merge is computed by synapse and is invalid where the target and the branch changed the same path, and the target changed none of the branch's paths since that commit. (d) At least one approval carries a passing `Check`. (e) The trailers are parsed strictly with a parser of synapse's own; approvals are never identified by the id of their commit. All of it goes into the threat model of M0. |
| Q4 | Who approves | Developers, each with their own SSH key: `synapse approve <branch>` in their clone, then they push the approval commit. An agent holds no key and no role, and it signs nothing. A person may sign a commit that an agent wrote; that Git signature approves nothing (Q2). People without Git approve from stage 3. |
| Q5 | Four eyes | Applies when the rule file names two or more people with roles: the approvals come from at least two different people. People are compared by their principal, not by their key. A Git signature on the tip counts for nothing. With one person, their own approval is enough and `verify` says so. Decided on 2026-12-27. |
| Q6 | The forge prevents, Git proves | The forge merges, with merge commits only; pressing merge is no approval. A required status blocks the button until the approvals cover every role. The CI has two jobs: a build without credentials, and the judging, which runs no code of the branch and uses the `synapse` and the rules of the target. A status is no approval and counts for nothing in `verify`. |
| Q7 | An invalid merge | A merge is judged by the signers and roles of the last valid commit below it on the first-parent line. After an invalid commit `verify` refuses everything until a repair that is valid under that last valid configuration. |
| Q8 | The trust root | The root of the target's line, a commit without parents, is the trust root. From release 1.2.0 the root is the lowest commit of the line whose configuration is accepted, and it may have one parent (ADR-0007). It is handed over only by a change that is valid under the signers before it and approved by people who together hold every role. A re-founding is a line with another root: `verify` refuses a root other than the one the caller names or, where none is named, the one it kept at its first run in the clone. The documents recommend a second holder or an offline backup key for every role. |
| Q9 | A release | A change of a path, such as a version file, that needs the release role; CI sets the tag after it has compared the tag's name with the file; `verify` judges the tagged commit by the line and knows no version. |
| Q10 | The check | One configured command; `init` writes a sandboxed command by default (srt where it is installed), a bare command is a visible choice of the project. |
| Q11 | The rule file | One TOML file, `.synapse/rules.toml`, with the check command, the roles and their holders, and the rules of paths to roles, where every matching rule adds its roles; `allowed_signers` beside it in Git's format; both are security paths; a `CODEOWNERS` is generated outside the core. |
| Q12 | Language and module | Go, module path `javafreedom.org/synapsdlc`; the first release is 1.0.0. |
| Q13 | A second reviewer | For every decision that changes what counts as a valid approval (the form of an approval, the judge's rules, the trust root, the meaning of the rule file), a reviewer on another model attacks it, by experiment where it can be tested, before the maintainer decides. Each phase of the workflow has a default model and reviews have a default model of their own; both are set in the workflow's definition and can be changed there. |
| Q14 | This project's own workflow | Slim: in a small change the intent with its acceptance criteria and the plan travel on the branch of the change and are approved with it; a planning branch first only where the change touches interfaces, schemas or security paths; no estimates. |

## M0. Foundation

- The repository with licence, notice, logos, the approved vision and
  a README of one page.
- One page that states the rules of the guarantee exactly: what an
  approval is, how roles follow from paths, the trust root and its
  handover, four eyes, an invalid merge and its repair.
- Few ADRs: the guarantee and the form of an approval; the rule file;
  the trust root; what stays outside.
- A threat model of one page: who can forge, replay, withhold or
  re-anchor what.

Done when: the rules page has passed a review by a second model and the
maintainer approved it.

## M1. `verify`

The judge, on fixture histories: valid and invalid approvals, roles by
path, revoked keys, a changed rule file, an invalid merge and its
repair, a re-founding, four eyes with one and with two people. Output
as text and as JSON.

Done when: every rule of the rules page has a fixture that passes and
one that fails.

## M2. `approve` and `init`

`approve` computes what the change needs, runs the configured check,
shows what is approved and writes the approval. `init` writes the rule
file and the first signer, which is the trust root.

Done when: a solo developer protects a new repository and merges an
approved change with plain Git, in a few minutes, from the README.

## M3. `check`, CI and the forge

`check` judges a presumed merge, for the author and for CI. A published
CI job for Forgejo first, then GitHub and GitLab, in two parts: a build
without credentials, and the judging with the synapse and the rules of
the target. A guide to the forge's settings: merge commits only, the
required check, the protected target.

Done when: on Forgejo two people approve a pull request and the forge
merges it; `verify` in a fresh clone agrees; a merge pushed around the
check is refused by `verify`.

## M4. The project governs itself

From the first commit the repository is under its own rules. This
milestone hardens it: the CI job in place, and the contributing guide
and the agent rules with the slim workflow (Q14) and the rule of the
second reviewer (Q13).

Done when: `verify` passes on the whole history of the repository, and
the retro of the first weeks is done.

## M5. Release 1.0.0

The documents: quickstart, the rules, keys and the trust root, the
forge guide, troubleshooting, and the two diagrams of the vision (the
seven phases; the process in lanes). The release itself through
existing tools (Q9).

Done when: the documents are complete, and the release
review found no blocker.

## After 1.0, in the core

`docs/plan-after-1.0.md` cuts this section and the next into
changes and names their order.

- A root with parents, so that a project with a history adopts
  synapse without a cut: the root is the lowest commit of the line
  whose configuration is accepted, and what lies below is not
  judged. Released with 1.2.0 (ADR-0007); before it such a project
  founded a new line.
- A candidate, proposed and not answered yet (ADR-0008, a named
  root above a history, attacked on 2026-12-30; built in 1.5.0 at
  the earliest): a change that eases an adoption. In
  1.2.0 an earlier commit of the line can block it: an accepted
  configuration of anybody's, a rule file of a higher format, or a
  top tree that the strict checks refuse. It changes what counts as
  a valid approval, so it gets a plan and an attack of its own
  (Q13).
- What the attack before 1.2.0 left (section D of the plan): the
  cost of the walk below the root, a tip under `refused` in `check`,
  a killed `init`, four texts. Released with 1.3.0, except that the
  search for the ancestors of the root still walks the whole
  history: ending it at the root changes what the judge says of a
  tip that leaves the line below the root, and gets a plan of its
  own.

The order after 1.3.0: first the line `SYNAPSE_COMMIT` of this
repository's jobs, once `main` holds the release. 1.3.0 brought the
second sandbox and the hook of the next section. 1.4.0 serves the open-source project that
adopts synapse: a contribution from a fork, tried on the Forgejo
both ways, the generated `CODEOWNERS`, the export and the freshness
check in `synapse/synapsdlc-tools`, which carry versions of their
own, and an option of `approve` in the place of the typed line
`yes`. Released with 1.4.0. GitHub comes with 2.0. The mapping
to controls comes when a user asks for it. The plan of the
reference workflow is written before that of the console.

## After 1.0, outside the core

Each outside the core: in a repository of its own, as a
contribution elsewhere, or as a small part of this repository that
the core does not need (`docs/plan-after-1.0.md` says where):

- The reference workflow: the skills as a plugin, the mapping of its
  phases to the rule file, presets for Spec Kit or OpenSpec. Its
  definition names a default model per phase and a default model for
  reviews, which differs from the one that wrote the work; a project
  changes both there (Q13). The profiles of the vision belong to it;
  how `synapse check` refuses the small profile when an item grows too
  large or changes interfaces is decided with it.
- The local console of stage 2: what waits for the person, items with
  their gates, ledger and flow. It supports and takes over nothing of
  the guarantee.
- A generated `CODEOWNERS`, so the forge requests the right reviewers.
- An export of `verify` as an in-toto statement and a SLSA source
  summary.
- A freshness check for releases: is this tip the current one.
- The mapping to controls (NIS2, ISO, DORA) as a document.
- A second sandbox for the check beside `srt`: podman, as an
  adapter behind the port of `init`. Released with 1.3.0.
- A `pre-merge-commit` hook that refuses an unapproved merge, for
  whoever wants it. It is a comfort and no part of the guarantee.
  Released with 1.3.0 as `contrib/pre-merge-commit`.

## Stage 3, decided then

Approvals by people without Git, with their own key; the forge's own
approve button as a weaker level; the identity provider; rules shared
by many repositories; the console as a server of the organisation, and
whether it takes approvals. Known so far:

- Each person signs with their own key; a server collects, shows and
  checks, and never signs an approval.
- A key the browser makes itself is not enough: it signs for any script
  of the page's origin without the person noticing. A page needs a key
  with a touch, a passkey or a hardware key; whether `ssh-keygen -Y
  verify` accepts such a signature is not checked.
- `approve` gets another way to name the key than `--key`, such as
  a variable of the environment. The option that takes the place of
  the typed line `yes` is built: `approve --yes`
  (`docs/plan-after-1.0.md`, G6).
- Whether the author and the committer of an approval and of a root
  stay the principal is thought over again.
- A landing without a merge commit, for an organisation that
  squashes or rebases. It changes the form of an approval, so it
  gets a plan and an attack of its own (Q13). Noted by the
  maintainer on 2026-12-29.

## Stage 4, the direction only

The console as the central, multi-tenant interface for all
stakeholders, as the vision describes it. Nothing of it is planned
here.

## Not in the core, at any stage

An item model, reports and review pages, a console, a server, a
platform with tenants. Where the vision names one of them, it comes
with the reference workflow or with the stages 2 to 4, beside the core:
`verify` needs none of them, and none of them approves.

## Not planned

A harness and a sandbox of synapse's own. synapse runs no agent.

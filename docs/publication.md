# What release 2.0.0 needs

Release 2.0.0 is the publication. Until then the repository lies on
the maintainer's own Forgejo and nobody else reads it. With 2.0.0
two things happen, and they are two steps:

1. **synapSDLC is published**: the repository, its history and its
   releases are open to everyone.
2. **The project moves to GitHub**: the public repository lies
   there, and changes reach `main` through it.

The aim is the developer of an open-source project, who is to find
`synapse`, try it in an afternoon, adopt it in a project with a
history, and send a first change without a key of their own. This
document lists what has to be true before the tag `v2.0.0`, and
section 9 cuts it into changes. A change that touches an interface,
a schema or a security path gets its plan first
(`docs/plan-after-1.0.md`).

2.0.0 changes no rule of the guarantee by itself. Where a change on
the way does, the release that brings it says so (`CHANGELOG.md`).

## 1. What only the maintainer can give

None of these can be found out or decided by an agent. Each is
needed before the first public push.

| What | Where it is needed |
|---|---|
| The owner on GitHub and the name of the repository. Given on 2026-12-30: the organisation `synapsdlc`, since `synapse` is taken there | the address in `README.md` and `docs/quickstart.md`, which stands as `<address of the repository>` today; the jobs; the tools |
| A contact for reports about security. Given on 2026-12-30: `synapsdlc@meine-dateien.info` | `SECURITY.md`, which does not exist yet |
| A code of conduct, and who answers a report under it | `CODE_OF_CONDUCT.md`, which does not exist yet |
| The accounts and their rights on GitHub | the settings of section 3; who may push a tag |
| The word that the history is published as it is | section 4 |

Kept for 2.0.0 by the maintainer on 2026-12-29 (section E5 of the
plan): the address, the security contact and the code of conduct.

## 2. What the releases before it bring

2.0.0 stands on them; none of this is built again for it.

- **1.3.0:** the hook that refuses an unapproved merge, podman as a
  second sandbox, the note of `check`, the cheaper walk below the
  root, an `init` that a kill leaves clean, and the texts a
  developer who arrives asked for.
- **1.4.0:** a contribution from a fork, tried on the Forgejo both
  ways; the tools around the core (`CODEOWNERS`, the export, the
  freshness check); the option
  of `approve` in the place of the typed line `yes`; what is known
  to differ on macOS.

A developer who arrives needs both: without the fork there is no
contribution from outside, and without the eased adoption a project
with a history may be blocked by one old commit. The eased adoption
is proposed and not answered (ADR-0008); it is built in 1.5.0 at
the earliest (G3 of `docs/plan-after-1.0.md`).

## 3. GitHub, tried

Points 1 to 3 were tried by hand on 2026-12-30 in a public
repository made for the trial; `docs/forge.md` has what was seen
under "GitHub". The rest is written and not tried. Before 2.0.0:

1. **The job `ci/github.yml` ran** in a repository on GitHub made
   for the trial: it judged a pull request of the repository and one
   of a fork, without running a line of the branch, and its token
   only read. Tried, with `synapse` built from a commit: the line
   that installs a version waits for the module path (section 5).
2. **The settings hold**, each tried as `docs/forge.md` tried them
   on Forgejo: merge commits only, no push to the target, a job of
   the branch with the same name that changes nothing. Tried, and
   not as this point was first written: a ruleset of a repository
   cannot require the workflow itself, so the check is required by
   its name and bound to GitHub Actions. That holds while the job
   of the target starts; where it does not, the job of a branch
   opens the merge. The choice below asks what the project says
   about it.
3. **A contribution from a fork on GitHub**, both ways of 1.4.0: the
   approvals pushed to the branch of the fork, and the second pull
   request. Tried; both work.
4. **This repository is judged on GitHub**: jobs under
   `.github/workflows` that judge, verify and judge a tag, as those
   under `.forgejo/workflows` do, with `synapse` built from the
   commit of a release. `.github/**` becomes a security path in
   `.synapse/rules.toml` and in `AGENTS.md`, in a change of its own
   before the first job.
5. **A job on macOS** runs the check, so that "supported and not
   tried" ends (`README.md`).
6. **GitLab** is not planned for now and holds nothing up. Its job
   in `ci/` stays marked as not tried.

## 4. The history that is published

The line of this repository stands on the root
`30fb20d9e9f1e63e67ef72a04d730cc638db3260`, and every approval names
commits by their ids. A history that is rewritten for the
publication has another root and no valid approval. So the history
is published as it is, or the project is founded again and says so.

Before the first public push:

- The history is read for what must not be public: names of
  machines, tokens, addresses of people. Today every commit carries
  one address, a `noreply` address of GitHub, and no document names
  the internal forge. The reading is repeated at the commit that is
  published, over the whole history and not the head alone.
- The root is written where people find it: `README.md` has it, and
  the page of the repository on GitHub repeats it.
- The tags `v1.0.0` to the last 1.x are pushed with the line, and
  `synapse verify --tag` finds each valid from a fresh clone of
  GitHub.

## 5. Installing by its name

`go install` cannot find `synapse` today: the module path
`javafreedom.org/synapsdlc` is not served, so the quickstart builds
from a clone. For 2.0.0 one line installs a named version:

- the module moves to the path of the repository on GitHub
  (the maintainer, 2026-12-30): `go.mod`, every import in `cmd` and
  `internal`, ADR-0004 and Q12 of `ROADMAP.md` change in one
  change, which is a pure renaming;
- the path ends in `/v2`, since Go installs a version from 2 on
  only from a module whose path names that major version:
  `go install github.com/synapsdlc/synapsdlc/v2/cmd/synapse@v2.0.0`.
  The tags of 1.x carry the old path and are not installed by a
  name; they are built from a clone, as before;
- `README.md`, `docs/quickstart.md`, `docs/init.md` and the three
  jobs in `ci/` install by that line, and the test of the quickstart
  runs it against the published version after the tag;
- the jobs of a project install a published version, which is the
  one line of `ci/forgejo.yml` that was never tried
  (`docs/forge.md`).

A release also offers built programs, through GitHub (the
maintainer, 2026-12-29). Before 2.0.0:

- a job on GitHub builds them from the tag, for Linux and macOS,
  and adds them to the release with their checksums;
- the documents say who built them, and how a person checks one:
  against the checksum, and against a build of their own from the
  tag that `synapse verify --tag` found valid;
- the job is a security path like the others under `.github/**`,
  and what it may write is the release and nothing else.

How the build is made the same on every machine, and whether the
checksums are signed, is a plan of its own.

## 6. What a developer who arrives finds

- `README.md` with the true address, the root, and a first page that
  needs no word of the project explained elsewhere.
- `SECURITY.md`: where a report goes, what answer to expect, and
  that the guarantee and its limits are `docs/threat-model.md`.
- `CODE_OF_CONDUCT.md`.
- `CONTRIBUTING.md` for a contributor without a key and without
  rights: fork, branch, pull request, what the job says, who
  approves, and how long that may take with one maintainer.
- Templates for an issue and a pull request that ask for what the
  maintainer needs to judge a change.
- No hint of the internal forge in any document, job or script.
- `synapse/synapsdlc-tools`, published with it or named as not yet
  public.

## 7. One maintainer

The project has one maintainer, and no second person holds a role.
Published, that is read by everyone, so the documents say it
plainly:

- what an approval of this repository proves (one person approved
  each change with their key) and what it does not (four eyes);
- what happens to the line when the key is lost: the backup key of
  `docs/keys.md` is made and tried before the publication;
- how a second maintainer would enter: a change of the rule file and
  the signers, approved by the first.

## 8. The release itself

- The release review of 2.0.0, with the attacks, the view of the
  documents and the view of a developer who arrives, on the state
  that is published and from a clone of GitHub.
- `make check` on the tip, in the sandbox, and the jobs on GitHub
  green on it.
- The change of `VERSION` to `2.0.0`, approved with the release role
  and tagged, as `docs/releasing.md` says.
- After the tag: the quickstart, run by hand from nothing on a
  machine that never held the repository.

## 9. The changes

Three groups. A is built without GitHub and may land in 1.5.0,
since it touches no rule of the guarantee. B needs a repository on
GitHub made for the trial, and the maintainer's word for it. C is
the publication.

A. Without GitHub:

1. **No hint of the internal forge.** A test in the check reads
   the documents, jobs and scripts for it; a script reads the whole
   history for names of machines, tokens and addresses (section 4).
   Built: the test `TestTheTreeNamesNothingInternal` and
   `scripts/read-history.sh`, both with the forms of
   `scripts/internal-hints.txt`. Run on 2026-12-30 over every ref:
   no line has one of the forms, and the history holds two
   addresses, the maintainer's `noreply` address of GitHub and that
   of the agent's attribution. Every commit of an agent also names
   the address of its session in a trailer; whether those are
   published is part of the maintainer's word on the history.
2. **One maintainer, said plainly** (section 7). The backup key is
   made and tried by the maintainer.
3. **What a developer who arrives finds** (section 6):
   `SECURITY.md`, `CODE_OF_CONDUCT.md`, the templates,
   `CONTRIBUTING.md` for a fork on GitHub.
4. **The plan of the built programs**: how the build is the same
   on every machine, the checksums, whether they are signed. A
   planning branch of its own.

B. On GitHub, in a repository made for the trial:

5. **`scripts/try-github.sh`**: the job `ci/github.yml`, the
   settings, a job of the branch with the same name, a fork both
   ways (section 3, points 1 to 3). `docs/forge.md` gets its
   section for GitHub. Written: the trial was made by hand on
   2026-12-30 and the section stands; the script holds the calls of
   the trial and has not run itself, since a run makes two more
   public repositories.
6. **`.github/**` becomes a security path**, in
   `.synapse/rules.toml` and `AGENTS.md`, before the first job.
7. **The three jobs under `.github/workflows`**: judge, verify,
   tag.
8. **The job on macOS** that runs the check.
9. **The job that builds the programs** from a tag and may write
   the release alone, as the plan of point 4 says.

C. The publication:

10. **The module takes its path**, a pure renaming, late in the
    stack.
11. **The line lies on GitHub in a private repository first.** The
    jobs are green there, `verify --tag` finds every tag valid from
    a fresh clone, and the history is read at the commit that is
    published. Nothing is public until the tag.
12. **The release**: the review from a clone of GitHub, `VERSION`,
    the tag, the repository made public, the quickstart by hand.

2.0.0 waits for 1.5.0, the eased adoption (ADR-0008): a developer
who arrives with a history needs it (section 2).

## Not needed for 2.0.0

Stage 3 of `ROADMAP.md` (approvals without Git, the identity
provider, shared rules, the landing without a merge commit), the
console, the reference workflow, the mapping to controls. Windows
stays with WSL.

## Choices

Each is a proposal of the agent; the maintainer's answer goes to
the marker.

<!-- answered: maintainer, 2026-12-30 -->
- **Where the project lives after the move.** Answer: as proposed.
  GitHub is the home after 2.0.0: pull requests and issues are
  there. Whether the Forgejo keeps a mirror is the maintainer's own
  matter and no part of the project.

<!-- answered: maintainer, 2026-12-30 -->
- **The module path.** Answer: not as proposed. With the move the
  module takes the path of the repository on GitHub, in the
  organisation `synapsdlc`; `javafreedom.org/synapsdlc` is given up
  and nothing is served. The agent's reading of the rest: the
  repository keeps its name, so the path is
  `github.com/synapsdlc/synapsdlc`, and the tools lie beside it as
  `github.com/synapsdlc/synapsdlc-tools`. The agent had proposed to keep the
  path. No package is exported, so no caller imports it; every line
  that installs changes once (section 5).

<!-- answered: maintainer, 2026-12-29 -->
- **What a release offers besides the source.** Answer: not as
  proposed. A release also offers built programs, through GitHub.
  The agent had proposed the source alone. Section 5 says what
  follows from it.

<!-- answered: maintainer, 2026-12-30 -->
- **The name of the program.** `synapse` is also the name of other
  software, such as the Matrix server and a service of Azure.
  Answer: the name is fine for now.

<!-- answered: maintainer, 2026-12-29 -->
- **Whether 2.0.0 waits for GitLab.** Answer: no. GitLab is not
  planned for now. The agent's reading of what follows: the job
  `ci/gitlab.yml` stays and stays marked as not tried, and the
  plan's word "GitHub and GitLab tried (2.0)" becomes "GitHub
  tried".

<!-- answered: maintainer, 2026-12-30 -->
- **The major version in the module path.** Go refuses to install
  `v2.0.0` from a module whose path does not end in `/v2`. Answer:
  as proposed, the path is `github.com/synapsdlc/synapsdlc/v2`. No
  package is exported, so a later major version changes the line
  that installs and nothing else. The other way: the publication
  stays a 1.x and the path stays short.

<!-- answered: maintainer, 2026-12-30 -->
- **Whether 2.0.0 waits for the eased adoption.** Answer: as
  proposed, it waits for 1.5.0; group A of section 9 is built
  beside it.

<!-- answered: maintainer, 2026-12-30 -->
- **The cut into changes.** Answer: as proposed, section 9, with
  the line in a private repository on GitHub before the tag.

<!-- answered: maintainer, 2026-12-30 -->
- **The required check on GitHub.** A ruleset of a repository
  requires the check by its name, and where the job of the target
  does not start, the job of a branch with that name opens the
  merge (`docs/forge.md`, "GitHub", point 6). Answer: a way without
  logic in `synapse`, where there is one. The agent's reading: as
  proposed, by settings and documents alone. The documents name the
  policy as a part of the settings, name the setting of GitHub that
  holds back the jobs of a fork until a person lets them run, and
  tell a project to open one pull request without an approval and
  see its check fail; the job that runs `verify` after every push
  to the target names an invalid merge in any case. The other way
  falls away: the documents of GitHub name rulesets of an
  organisation for its paid plans alone, so a project on the free
  plan cannot require the job file itself.

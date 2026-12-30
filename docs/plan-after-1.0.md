# The plan after release 1.0.0

Status: approved 2026-12-29, the sections F and G by the
maintainer's answers of that day at their markers under "Choices"

`ROADMAP.md` names what follows release 1.0.0. This plan cuts all of
it but stage 3 into changes, and adds what the release review left
open. Each change is one branch, built as `docs/plan.md` says under
"How an increment is built"; a change of different kind does not wait
for another unless the plan says so. No estimates (Q14).

The check without the signature (PDR-0010) is built and stands
before this plan.

## A. What the release review left open

Small changes of this repository, each with its tests first. None
changes what counts as a valid approval.

1. **No merge driver in a presumed merge.** `approve` and `check`
   had Git make the presumed merge; a merge driver that the clone's
   configuration names, with attributes of the working tree, ran
   there. Done when: a clone that names a merge driver for a path of
   the change runs nothing of it in `approve` and in `check`, and the
   presumed merge is the one Git makes without it. Built.
2. **The fixtures that are missing.** L5 with a tag that names no
   commit, I2 with an approval that does not count on a repair, the
   clauses of A2 that have none; and the tests that can pass for the wrong
   reason are bound to their reason. Tests only. A fixture that shows
   a fault of the judge stops this change and goes to the maintainer.
   Built; no fixture showed a fault. The review spoke of five
   clauses of A2 and its list is not kept; eight had no fixture.
3. **`verify --tag` reads the type the tag states.** Done when: a tag
   whose header names another type than the object it points to gets
   no verdict, as Git refuses it. Built.
4. **What the commands say.** A wrong use names its reason before the
   usage; `check` does not say "would be invalid" where the run was
   refused; `verify --root` in a clone that keeps nothing does not
   speak of a kept root; `sshkeygen` names the file it could not
   read; the words of the check are shown quoted; a path that is a
   submodule is named as one; the hint for the merge names a branch
   whose name is odd in a form that Git takes; one merge is "1 merge".
   Built.
5. **What a killed check leaves.** A run of `approve` removes the
   places of earlier runs of the same clone that no process holds,
   and does not follow a link at the place of the check. Built; its
   choice in `docs/approve.md` is answered.
6. **The image of the jobs by its digest.** The three jobs of this
   repository and `ci/forgejo.yml`, `ci/gitlab.yml` name the image of
   Go by digest. A security path (`.forgejo/**`). Built: Go 1.25.14,
   the digest as the registry stated it on 2026-12-29.
7. **`check` names the kind of a path.** A path of the change that
   is a symbolic link or a submodule is named as one by `check` as by
   `approve`, in the text and in the JSON. A branch of its own.
   Built: the JSON has the new field `kinds`.

Release 1.1.0 holds A1 to A7, the check without the signature and
what its release review found. The jobs of this repository built
the judge from a commit before it (`SYNAPSE_COMMIT` in
`.forgejo/workflows`) until release 1.2.0 was out: since a change of
its own, that line names the commit of `v1.2.0`.

## B. In the core: a root with parents

A project with a history adopts synapse without a cut: the root is
the lowest commit of the line whose configuration is accepted, and
what lies below is not judged (`ROADMAP.md`).

This changes what counts as a valid approval: the root, L1 to L7 and
T3 are touched. So it comes in three steps, and nothing of it is
built before the second:

1. A proposal on a planning branch: the changed rules in
   `docs/rules.md` as open choices, an ADR that replaces what
   ADR-0003 says of the root, and the fixtures the rules need. Proposed
   on 2026-12-29: ADR-0007, and the choices O33 to O38 in section 9
   of `docs/rules.md`.
2. The attack by a reviewer on another model (Q13), by experiment on
   the proposal; its findings go to the maintainer with the
   proposal. Done on 2026-12-29: ADR-0007 holds the findings under
   "The attack", and the proposal changed with them.
3. After the maintainer's answer: the increment, tests first, with
   `init` in a repository with a history as its user. Built on
   2026-12-29 on the maintainer's answer to O33; O34 to O38 and O40
   are built as proposed, and the maintainer answered them so the
   same day, after the attack on what was built.

Release 1.2.0 holds B and what its release review found. What the
attack of that review left is section D.

## C. Outside the core

`ROADMAP.md` says of these: each in its own repository or as a
contribution elsewhere. The core does not change for any of them.

1. **The hook that refuses an unapproved merge.** A `pre-merge-commit`
   hook that runs `synapse check` on the branch; a comfort.
2. **A second sandbox.** An adapter behind the port of `init`, such
   as podman.
3. **A generated `CODEOWNERS`** from the rule file.
4. **An export of `verify`** as an in-toto statement and a SLSA
   source summary, from `verify --json`.
5. **A freshness check for releases:** is this tip the current one.
6. **The mapping to controls** (NIS2, ISO, DORA) as a document.
7. **The reference workflow:** the skills as a plugin, the mapping of
   its phases to the rule file, presets, default models per phase.
8. **The local console of stage 2.**

Each of 7 and 8 is a product of its own and gets a plan of its own
before anything of it is built; this plan only places them.

## D. What the attack before 1.2.0 left

The attack on `init`, `approve` and `check` in the release review of
1.2.0 showed six things that release 1.2.0 does not change. None of
them lets an approval count that should not.

1. **The cost of the walk below the root.** Every run reads the whole
   history below the root, and its time and memory grow with it
   (`docs/verify.md` has the numbers). A change of its own, tests
   first: equal top trees are read once, the messages below the root
   are not kept, and the search for the root's ancestors ends at the
   root.
2. **A tip under `refused` in `check`.** A commit that is no approval
   and so itself the tip (A1) is listed under "refused, whoever
   approves" and in `refused` of the JSON, also where the verdict is
   `would be valid`; `approve` shows it as a note. The JSON is an
   interface, so a planning branch comes first.
3. **Without a sandbox the check reaches the agent.** A check that a
   project runs bare can ask the ssh-agent of the caller, also under
   `--check-only`. The documents say so (`docs/approve.md`,
   `docs/threat-model.md`); nothing more is built.
4. **A killed `init`.** After the ref moved it leaves the deletion of
   the two files staged; committing them breaks the line.
5. **One old top tree blocks an adoption.** A top tree anywhere below
   the root that the strict checks refuse, such as one with the mode
   `100664`, ends every run. This belongs to the change that eases an
   adoption.
6. **Four texts.** `.synapse` as a submodule or a link in the head
   gives the raw error of Git; `init` on a second branch, while the
   clone keeps another root, prints a hint for `verify` that ends
   with the status 3; `check` names the lowest commit as `root` on a
   line without a root; the line `needs` is empty for a tip below the
   root. Built: `init` refuses such a head with the status 1 and
   says what to do; its hint names `verify --root` where the clone
   keeps another root; `check` names no root on a line without one
   and adds the reason of L2; the line `needs` says `no role`.

## E. What the release review of 1.2.0 left

Texts and documents that the view of a developer who arrives asked
for. None changes what counts as a valid approval.

1. **The reason of a wrong use, again at the end.** A wrong use
   prints its reason, an empty line and the whole usage; the reason
   scrolls away. The reason is printed once more after the usage.
   Tests first. Built.
2. **The first page explains its words.** `README.md` says what a
   target, a line, a principal and four eyes are where it first
   names them, points to `docs/glossary.md` and says where `srt`
   comes from. Built.
3. **Three texts.** "below 30 commits of the line" is explained;
   `approve` does not say "push the branch" in a clone without a
   remote; the help of `init` says that the status 2 also answers a
   line that is founded already. Built, and the third otherwise
   than planned: a line that is founded already is the status 1, so
   the help says that, and of the status 2 that it also answers a
   branch on which `verify` would give no verdict.
4. **`AGENTS.md` and the root.** `synapse approve --check-only` needs
   `--root` in a fresh clone; the file says so. A security path.
   Built.
5. **The address of the repository, a security contact and a code of
   conduct.** Not known before the project is published on GitHub.
   Kept for 2.0.

## F. What 1.3.0 still needs

E1 to E4 and D6 are built. What follows closes 1.3.0. F1 to F3
touch an interface or a security path, so they are built after this
plan is merged; F4 and F5 are changes of their own, tests first.

1. **The hook (C1).** `contrib/pre-merge-commit`, a shell script: it
   reads the commit that is merged from the variable `GITHEAD_<id>`
   of Git, since `MERGE_HEAD` is written after the hook ran, and the
   target from `HEAD`, runs `synapse check --target <target> <commit>` and
   refuses the merge where the status is not 0. A test merges with
   Git in a repository that has the hook: an approved branch merges,
   an unapproved one does not. The test reads the file, so
   `.synapse/sandbox.json` shows `contrib` to the check: a security
   path, in a branch of its own that is merged before the hook.
   `docs/check.md` says how to install it, and that it is a comfort:
   `git merge --no-verify` passes it, and `verify` finds that merge.
2. **The second sandbox (C2).** `init --sandbox podman --image
   <image>` writes the check as `podman run --rm --network=none
   --userns=keep-id --volume .:/work --workdir /work <image>
   <check>`. Tried by hand on 2026-12-29 with podman 6.2.1: the
   tree is mounted by its relative name, the check writes into it as
   the person, and no name resolves. `--sandbox srt` is the default;
   `--no-sandbox` stays. An adapter `internal/adapter/podman` behind
   the port of `init`; where the named sandbox is not installed,
   `init` refuses and names both others.
3. **A tip under `refused` in `check` (D2).** A tip that is no
   approval (A1) leaves `refused` in the text and in the JSON; the
   JSON gets the field `note` with its rule and text, and the text
   shows it as the line `note`, as `approve` does. `refused` then
   holds only what makes the merge invalid whoever approves.
4. **The cost of the walk below the root (D1).** As section D says.
   Done when a test shows that a history of some thousand commits
   below the root is read with one pass over its commits, keeps none
   of their messages, and reads equal top trees once.
5. **A killed `init` (D4).** `init` writes the two files into the
   working tree and the index before it moves the branch, and takes
   them back where the founding fails. A run that is killed between
   the two leaves two new files and no moved ref, which the next run
   names ("the working tree holds ... already"); it leaves no
   staged deletion any more.

F1 to F5 are built and released with 1.3.0. F1 is built otherwise
than planned in one point: the hook reads the commit that is merged
from the variable `GITHEAD_<id>`, since Git writes `MERGE_HEAD`
after the hook ran. Of F4 the search for
the ancestors of the root is left: it still walks the whole history
(`ROADMAP.md`). The release review of 1.3.0, with the view of a
developer who arrives and the view of the documents, follows the tag
(the maintainer, 2026-12-30): what it finds goes into 1.4.0.

## G. Release 1.4.0

1.4.0 serves the developer of an open-source project who adopts
synapse and takes contributions. GitHub itself waits for 2.0, with
the publication.

1. **A contribution from a fork.** An approval is a commit on the
   branch, and a contributor's branch lies in a fork that the
   maintainer cannot always write to. Two ways, both tried on the
   Forgejo in repositories made for the trial, and written into
   `CONTRIBUTING.md`, `docs/forge.md` and `docs/troubleshooting.md`:
   the maintainer fetches `refs/pull/<n>/head` into a branch,
   approves it, and (a) pushes the approvals to the branch of the
   fork, where the contributor allowed that, so that the forge
   merges the same pull request; or (b) pushes the approved branch
   to the project and opens a pull request from it, which names the
   first. In both the contributor's commits keep their ids and their
   author. Done when: both ways ended in a merge that `verify` finds
   valid, the job judged the fork's pull request without running a
   line of it, and the documents take a newcomer and a maintainer
   through each step. Where the trial shows that a command is
   missing, such as an `approve` that takes the ref of a pull
   request, that is a plan of its own.
   Tried on 2026-12-30 with `scripts/try-fork.sh`: all four parts
   passed (`docs/forge.md`, "A pull request from a fork"), and the
   three documents are written. No command was found missing: a
   fetch into a branch and `approve` of it do. Not tried: the tick
   of the contributor, since the account of the trial could write
   to the fork in any case.
2. **The comfort around the core (C3 to C5)**, in
   `synapse/synapsdlc-tools`: one Go module, three small programs,
   none of which judges. They read what `synapse verify --json`
   writes and the rule file of a commit; the core does not change
   and exports no package for them.
   - `synapse-codeowners`: writes a `CODEOWNERS` from the rule file,
     one line per rule and one for `default`; a table in its
     configuration maps a principal to the name the forge knows. It
     refuses a rule file whose format it does not know.
   - `synapse-export`: turns the JSON of `verify --commit` into an
     in-toto statement with a SLSA source summary. It signs nothing
     and says so: the statement is as good as the run of `verify`
     that it was made from.
   - `synapse-fresh`: says whether a tag names the head of the
     target as a remote shows it now, and how many merges lie above
     it. It asks the remote and trusts it for nothing else.
   Each gets its tests first and a page in that repository; this
   repository names them in `README.md` under "Where to read on".
   The repository gets its own root, rule file and check with its
   first commit.
   Built on the branch `tools` of that repository, tests first, and
   named in `README.md`. The repository is founded by the
   maintainer, since the root is signed; the branch is then brought
   onto the root and approved as its first change. Tried so in a
   repository made for the trial, with a key made for it: the check
   passes in the sandbox that `init` writes.
3. **The change that eases an adoption** (the candidate of
   `ROADMAP.md`, with D5). It changes what counts as a valid
   approval, so it comes as B came: a proposal on a planning branch
   (an ADR, the rules as open choices, the fixtures), the attack by
   a reviewer on another model, the maintainer's answer, then the
   increment. The proposal names every way in which an earlier
   commit blocks an adoption in 1.3.0 and says for each what the
   root may pass over, and what it must not.
   Proposed as ADR-0008, a named root above a history, with the
   choices O41 to O45 of `docs/rules.md`. The attack is made
   (2026-12-30) and stands in the ADR with what the agent proposes
   after it: the reviewer would not take the proposal as written,
   since a misread id of the root and one plain push give a line
   that is called valid. The maintainer's answer is still to come;
   nothing of it is built, so the increment is 1.5.0 (the answered
   choice "G3: the versions").
4. **macOS.** Supported and not tried by the project. 1.4.0 names
   in `docs/troubleshooting.md` what is known to differ (the
   sandbox, a file system that folds case) and asks for reports; a
   job on macOS comes with GitHub in 2.0. Written.

5. **A candidate: a landing without a merge commit.** Today every
   change reaches the target as a merge commit, and a project that
   squashes or rebases must change its habit. The maintainer wants
   this softened (2026-12-29). It changes the form of an approval
   and the rules of the judge, so it gets a plan and an attack of
   its own (Q13). It is noted for the enterprise version, the
   stage 3 of `ROADMAP.md`; nothing of it is in 1.4.0. The agent's
   first thought, to be attacked: an approval that is signed over
   the commit of the target and the tree of the result, not over a
   tip, and that travels in the message of the commit that lands.

6. **An option in the place of the typed line `yes`.** `approve`
   asks before it signs, and only the typed line `yes` approves; the
   option was a matter of stage 3. The maintainer takes it into
   1.4.0 (2026-12-29). `approve --yes` shows what a run shows, runs
   the check, and signs without the question; every refusal stays,
   and the exit statuses stay. The form of an approval and the rules
   of the judge do not change: `verify` cannot tell such an approval
   from a typed one, as it cannot tell today whether a person or a
   program typed the line. What keeps a program from signing stays
   the key: a passphrase, an agent that asks, a touch
   (`docs/keys.md`). It changes the interface of `approve`, so it is
   built after this plan is merged, tests first, and attacked with
   the rest of 1.4.0 before the release. Done when: with
   `--yes` nothing is read from the input and no question is
   written; without it the run is as before; `--yes` with
   `--check-only` is a wrong use; `docs/approve.md` says what the
   option gives up and rewrites its choice "Only the typed line
   `yes` approves", `docs/keys.md` and the usage name the option,
   and `AGENTS.md` needs no change, since an agent has no key (F4).
   Built and attacked: the option reads nothing, and every refusal
   stays (section J).

7. **The attack before the release.** A reviewer on another model
   attacks 1.4.0 before it is tagged, by experiment where it can be
   tested: the two ways of a fork, the tools, `--yes`, and the
   change that eases an adoption, which has its own attack as well
   (G3). The findings go to the maintainer with the release review.
   Made on 2026-12-30; what it found is section J.

Not in 1.4.0: the mapping to controls (when a user asks), the
reference workflow and the console (plans of their own, the
workflow first), GitHub tried (2.0; GitLab is not planned for now),
stage 3.

G1, G2, G4, G6 and G7 are released with 1.4.0, with what the
sections H, I and J name. The tools of G2 carry versions of their
own and are founded by the maintainer. G3 waits for the
maintainer's answer and is 1.5.0; G5 is stage 3.

## H. What the release review of 1.3.0 left

The review followed the tag (the maintainer, 2026-12-30), and what
it found goes into 1.4.0. Three views: the attack of a reviewer on
another model, the documents against the code, and a developer who
arrives and adopts synapse for a project with a history. Each view
worked in a clone of its own at `v1.3.0`. H1 to H4 change behaviour
or an interface and are built tests first, H1 after its choice is
answered; H5 and H6 are documents.

1. **The check that `init` writes cannot write.** `init` writes the
   check as `srt -- <check>`, and `srt` without settings of the
   person lets the check write nowhere, not even into the merge
   result: `go vet` fails on its cache, a `make` that writes a file
   fails with "Read-only file system", and `approve` says "the
   check failed". The quickstart's check only prints, so it passes.
   Shown by the newcomer and tried again by the agent (`srt --
   touch here.txt` in a new directory). A developer who adopts
   meets it with the first real check, and the documents show no
   settings file but this repository's own. Proposed: `init` writes
   `.synapse/sandbox.json`, which lets the check read and write the
   merge result and nothing of the home directory and names no
   network, and writes the check with `--settings
   .synapse/sandbox.json`, as this repository has it; `docs/init.md`
   and `docs/troubleshooting.md` say how to widen it. It changes
   what `init` writes, so its choice comes first.
2. **A second person.** `docs/keys.md` gets the steps to add a
   person, both files, and what changes then (four eyes, F1). P7
   says of a signers line with a comment after the key "holds
   another option than namespaces": the text names the bytes after
   the key. Tests first for the text.
3. **Texts that leave a person without the next step**, tests
   first:
   - `verify` of an invalid line names the last valid head, which
     `docs/troubleshooting.md` promises today and the report does
     not print, and for L1 the way back;
   - `check` and `approve` of a name that is no branch and is a
     remote branch name the full ref;
   - `check` of a tip above an approval says that an approval lies
     below the tip;
   - `approve` of the target itself says that the branch of the
     change is named;
   - `init` without `srt` names the command that installs it, and a
     root that Git did not sign names `ssh-add`;
   - `init` with an image named by a tag says that a digest pins it.
4. **The hook is quiet where the merge is valid**, and says only
   what refuses. Tests first.
5. **The documents against the code.** Each is a line or a
   paragraph:
   - `docs/init.md`: the table of options lacks `--sandbox` and
     `--image`; the answered choice on `srt` reads as if the refusal
     ended with podman; `--` before the check is optional in the
     code and required in the page.
   - `CONTRIBUTING.md` offers the hook and the generated
     `CODEOWNERS` as changes that stand ready; the hook is built,
     and `CODEOWNERS` belongs to `synapse/synapsdlc-tools`.
   - `CHANGELOG.md` of 1.3.0 does not name the new text of the line
     `below` of `verify`, which a caller of the text may read.
   - `docs/troubleshooting.md` quotes the refusal of an RSA key as
     the public file gives it; the private file, which the
     quickstart names, gives another text.
   - `docs/ci.md` says one line of `ci/forgejo.yml` has not run,
     the file itself says two, and three differ from the job that
     ran. `ci/github.yml` and `ci/gitlab.yml` run `check` without
     `--root`, `ci/forgejo.yml` with it, and PDR-0006 says the job
     needs no setting.
   - `docs/plan-after-1.0.md`: F1 says the hook reads `MERGE_HEAD`,
     and it reads `GITHEAD_<id>`; A5 says a choice is open in
     `docs/approve.md`, and none is.
   - PDR-0009 says the rules of `verify` change only with a new
     version of the signed bytes; 1.2.0 changed them without one
     (O38). A note in the record.
   - ADR-0006 says only adapters touch files; `approve` resolves
     the links of the merge result itself. A note, or the code
     moves into the adapter.
   - `docs/plan.md` says the linter lies below `.cache`; it lies
     outside the tree.
   - `docs/keys.md` and `docs/troubleshooting.md` say that four
     eyes applies where the roles of a change name two people; F1
     and the judge ask it of every change once the rule file names
     two people with roles. Found by the agent while reading for
     H7.
   - `VISION.md` asks a `Signed-off-by` of a contribution and
     `CONTRIBUTING.md` asks none: a choice.
6. **Words.** `docs/glossary.md` gets forge, found, role, sandbox,
   hook, planning branch and stage; its security path covers
   `VERSION`; `README.md` says "run `init` with `--sandbox podman`
   or `--no-sandbox`" where it says "found with podman", names the
   check against `synapse check`, and says before the quickstart
   that an approval is a commit on the branch and that no commit
   reaches the target directly any more.
7. **What would keep a project from adopting**, as the newcomer
   named it and beside H1: the sandbox is an npm package; every
   approver builds from a clone with Go (built programs come with
   2.0.0); a second person with any role turns four eyes on for
   every change, and no rule says "either of us is enough" (F1): a
   choice; no command adds a person or a key.

Not taken up again, since the maintainer answered them: a wrong use
prints the whole usage (E1); merge commits only (G5).

The three choices of this section are answered (2026-12-30): H1 as
proposed, `init` writes the settings of the sandbox; no sign-off is
asked, and `VISION.md` says so as its version 2; H7 is no part of
1.4.0.

## I. What the attack on 1.3.0 left

The attack of the release review came after section H was written:
a reviewer on another model, in clones of its own at `v1.3.0`, by
experiment. It built 1.2.0 and 1.3.0 and found no history on which
the two give another root or another verdict (300 histories below
the root, 60 above it, 240 branches merged with Git against what
`check` said before). Nothing breaks the guarantee and nothing
loses data of a person. What it found goes into 1.4.0; I1 to I6
change behaviour and are built tests first.

1. **The hook judges the presumed merge, not the tree that Git
   commits.** `git merge --no-ff -s ours` passes the hook, since
   `check` finds the merge that synapse computes valid, and `verify`
   then finds the commit invalid (M3). So does every option of
   `-s` and `-X` that changes the tree. The hook compares the tree
   that Git is about to commit with the tree of the presumed merge
   and refuses where they differ: it names the tree to `check` with
   the new option `--tree <id>`, and `check --json` names the tree
   of the presumed merge.
   `docs/check.md` says that a clone with `core.hooksPath` set does
   not run the hook.
2. **With podman a check word below `.synapse/` never runs.**
   `approve` takes such a file from the target and names it by its
   place outside the merge result, which the container does not
   hold. No check passes then, also not of the change that would
   mend it. `init --sandbox podman` refuses such a word and says
   why.
3. **`init` takes any name for the image, and podman loads a
   missing image over the network.** A name with a blank, a control
   character or no name before `@` founds a line on which no check
   passes. `init` refuses a name that is no reference of an image
   by its form, and writes the check with `--pull=never`, so that a
   missing image fails the check and nothing is loaded while a
   person approves.
4. **A check word spelt `./.synapse/<file>` runs the file of the
   branch.** `approve` takes from the target only a word that
   begins with `.synapse/`. Where the word names a settings file of
   the sandbox in another spelling, the branch sets the limits of
   its own check. `approve` and `check` read the word as a path:
   every spelling that leads below `.synapse` is taken from the
   target, also after `=` in an option. The rule file is judged as
   before (P5 does not change).
5. **`init` founds while `git am` or a rebase is not ended.** The
   commit that is continued then lies above the root with one
   parent, and the line is invalid. `init` refuses there, as it
   does in a merge.
6. **`init` ends with the status 141 after it founded**, where
   nobody reads its output. It ends with 0 once the line is
   founded.
7. **Texts.** The hook says that `synapse` is not found where it is
   not; the last line of `approve` names the target that the merge
   goes into; `CHANGELOG.md` of 1.3.0 says "two new files" of a
   killed `init`, and it may be one.

Not tried by the attack and named in the documents as not tried: a
host with SELinux, where the tree mounted into the container needs
a label; podman on macOS.

## J. What the attack on 1.4.0 left

The attack of G7: a reviewer on another model, in a clone of its
own at `6da639a`, by experiment, with 1.3.0 built beside it. On 70
random histories with 700 operations the two give the same
verdicts, and a line founded by one is read the same by the other.
Nothing breaks the guarantee. Two findings lock a line, one loses
work of a person. J1 to J6 change behaviour and are built tests
first, on one branch.

1. **With `srt` and the settings that `init` writes, a check word
   below `.synapse` never runs.** `approve` writes the file of the
   target beside the merge result, below the cache, which the
   settings hide with the home directory. No check passes then,
   also not of the change that would mend it: the lock of I2 again.
   The settings let the check read `../target`. Tried with `srt`
   0.0.83: the file is read, it cannot be written, and what else
   lies beside the merge result stays hidden.
2. **A word that names `.synapse` itself stops every check**, such
   as `--exclude-dir=.synapse`, and so locks a line that 1.3.0
   checked. I4 read the directory as a file that the target lacks.
   A word that names a directory there is given to the check as
   the target holds it, with its files at any depth, as a file is
   (the maintainer, 2026-12-30). So a directory below `.synapse`,
   which stopped the check up to 1.3.0, runs it too. A pattern
   below `.synapse` after `=` stops the check, which is new with I4
   and stays; `CHANGELOG.md` says so. See the choice J2.
3. **`init` takes a transport of podman as the name of an image.**
   With `oci-archive:img.tar` the image is a file of the branch:
   the branch runs its own container, under the role of that path
   alone, and podman keeps it under the name the file states.
   `init` refuses the transports.
4. **The way back of `verify` drops work.** `git reset --hard`
   moves whatever branch is checked out and drops what is not
   committed, and the text was written for the branch of a remote
   as well. It says where the command is run, and names none for
   what is pushed. (That the commit is kept as a branch first came
   with the release review.)
5. **The note by W1 is written for any commit below the tip that
   has the form of an approval**, also one that names another
   commit. It is written where the approval names the commit it
   stands on, and says which.
6. **`approve HEAD` names a command that makes a branch `HEAD`.**
   The head of a remote is no branch of that name.
7. **Not seen by the reading of a word**, and now named in
   `docs/approve.md`: a path that leaves the merge result and comes
   back by its name, and one through a link of the tree.

What stays as it is: on a line whose approved head was moved
forward without a merge, every branch gets the note of J5. That
line is invalid by L1 in any case.

Not tried by the attack: macOS, SELinux, a repository with sha256
and `--tree`, the jobs on the forge, a key in an agent.

## The order

A1 first, since code of a clone runs where none should. Then A2 to
A7 in any order. B1 and B2 beside them, B3 after the answer. C1 to
C6 after A, C7 and C8 after B.

## Choices

Each was a proposal of the agent; the maintainer's answer stands at
the marker.

<!-- answered: maintainer, 2026-12-29 -->
- **Where C lives.** Answer: as proposed. C1 and C6 in this repository, as
  `contrib/pre-merge-commit` and `docs/controls.md`, since they are a
  script of twenty lines and a document; C2 in this repository as a
  second adapter, since `init` must know it to offer it; C3, C4 and
  C5 as small programs in one new repository, `synapse/synapsdlc-tools`,
  that read `verify --json` and the rule file and never judge; C7
  and C8 each in a repository of its own. The other way, one
  repository for all of C, keeps one place and mixes a plugin, a
  console and three filters.

<!-- answered: maintainer, 2026-12-29 -->
- **Who makes the new repositories.** An agent changes nothing on the
  forge without the maintainer's word. Answer: the maintainer makes
  them, or says the word for each.

<!-- answered: maintainer, 2026-12-29 -->
- **The second sandbox is podman.** Answer: as proposed. `init --sandbox podman`
  writes a check that runs in a container without network, with the
  tree mounted; `srt` stays the default. Which image the container
  uses is the project's to say, so the option needs one more word.

<!-- answered: maintainer, 2026-12-29 -->
- **The next version.** Answer: as proposed. 1.1.0 after A and the check without
  the signature, with a release review as before 1.0.0; B is 1.2.0,
  since it changes the rules. C1, C2 and C6 go with the version that
  is next when they are done.

<!-- answered: maintainer, 2026-12-29 -->
- **A2: eight clauses, not five.** Answer: the eight stay.

<!-- answered: maintainer, 2026-12-29 -->
- **A4: what `check` answers where no merge was judged.** Answer:
  `refused`, in the text and in the JSON, where the kept root or
  head, the named root or L6 refuses the line, and also above an
  invalid root (L4). The exit status stays: 3 for the kept and the
  named root, 1 for L6 and L4. A tip that is the head of the target
  (M3) stays `would be invalid`.

<!-- answered: maintainer, 2026-12-29 -->
- **A4: the kind of a path.** Answer: `approve` names a symbolic link
  and a submodule now; `check` follows on a branch of its own (A7).

<!-- answered: maintainer, 2026-12-29 -->
- **A4: the hint for the merge.** Answer: always the full ref name in
  single quotes; no rule for names apart. The agent had proposed the
  plain name where the shell and Git read it as the branch.

<!-- answered: maintainer, 2026-12-29 -->
- **A4: a wrong use.** Answer: as proposed, the reason, an empty line
  and the whole usage.

<!-- answered: maintainer, 2026-12-29 -->
- **The stack is merged before A5 and A6.** Answer: yes.

<!-- answered: maintainer, 2026-12-29 -->
- **The console and the workflow wait for their plans.** Answer: yes;
  their two plans are written after A and B stand, not beside them
  (one unapproved plan at a time).

<!-- answered: maintainer, 2026-12-29 -->
- **The order after 1.2.0.** Answer: as proposed. First the line
  `SYNAPSE_COMMIT` of the jobs, once `main` holds a release. Then
  1.3.0 with C2 and C1, since `init` refuses without `srt`. The
  change that eases an adoption is a candidate in the core, with a
  plan and an attack of its own. C3 to C5 follow in
  `synapse/synapsdlc-tools`, which the maintainer made on 2026-12-29.
  C6 comes when a user asks for it. The plan of C7 is written before
  that of C8.

<!-- answered: maintainer, 2026-12-29 -->
- **What the attack before 1.2.0 left (D).** Answer: as proposed.
  None of it holds up 1.2.0. D1 is a change of its own after 1.2.0.
  D2 follows after 1.2.0, with a planning branch. D3 stays with the
  text. D4 follows after 1.2.0. D5 is part of the candidate that
  eases an adoption. D6 is collected for 1.3.0.

<!-- answered: maintainer, 2026-12-29 -->
- **What the release review of 1.2.0 left (E).** Answer: E1 as the
  reason repeated after the whole usage; the other way, the usage of
  the one command alone, was the agent's proposal and was not taken.
  E2, E3 and E4 as proposed, with 1.3.0. E5 is kept for 2.0: the
  address, the security contact and the code of conduct matter once
  the project is published on GitHub, and are not known before.

<!-- answered: maintainer, 2026-12-29 -->
- **F1: where the hook lies, and the sandbox.** Answer: as proposed.
  `contrib/pre-merge-commit`, tested by the check, so
  `.synapse/sandbox.json` shows `contrib` to it. The other way keeps
  the security path untouched: the hook is not tested by the check,
  only tried by hand.

<!-- answered: maintainer, 2026-12-29 -->
- **F2: the words of `init` for podman.** Answer: as proposed. `--sandbox
  <srt|podman>` and `--image <image>`, the image named as the
  project wants it, by digest in the documents' example. The check
  is written with `--network=none` and the tree mounted for writing.
  The other way mounts the tree for reading and gives the check a
  directory of its own to write to; then a check that writes its
  cache below the tree, as this repository's does, fails.

<!-- answered: maintainer, 2026-12-29 -->
- **F3: the name of the new field.** Answer: as proposed. `note`, an object
  with `rule` and `text`, and the tip leaves `refused`. A caller that
  reads `refused` to find a tip that is no approval must read `note`
  from 1.3.0 on; `CHANGELOG.md` says so.

<!-- answered: maintainer, 2026-12-29 -->
- **G1: which way for a fork comes first in the documents.**
  Answer: as proposed. (a), the push to the branch of the fork, since the pull
  request and its talk stay one; (b) as the way where the
  contributor did not allow it.

<!-- answered: maintainer, 2026-12-29 -->
- **G2: how the tools read the rule file.** Answer: as proposed, with a parser
  of their own for the few forms they need, tested against the rule
  files of this repository's fixtures; they refuse what they do not
  know. The other way, a command of the core that writes the rule
  file as JSON, is a new interface of the core for a comfort.

<!-- answered: maintainer, 2026-12-29 -->
- **G3: the versions.** Answer: as proposed. 1.3.0 holds F and E; 1.4.0 holds
  G1, G2 and G4, and G3 where its answer came in time, else G3 is
  1.5.0. The tools carry versions of their own.

<!-- answered: maintainer, 2026-12-29 -->
- **A trial on the forge for G1.** It needs two repositories made
  for it, one as the fork, and a second account or an organisation
  for the fork. The agent makes and deletes them only on the
  maintainer's word. Answer: the word is given for
  this trial.

<!-- answered: maintainer, 2026-12-29 -->
- **G5: when the landing without a merge commit is planned.**
  Answer: it is noted for the enterprise version, the stage 3 of
  `ROADMAP.md`, and is planned with it, with its attack (Q13). The
  agent had proposed to plan it after G3.

<!-- answered: maintainer, 2026-12-29 -->
- **G6: the word of the option, and what comes with it.** Answer:
  as proposed. `--yes`, and nothing else. The other half of the
  roadmap's item, another way to name the key than `--key`, such as
  a variable of the environment, stays in stage 3.

<!-- answered: maintainer, 2026-12-29 -->
- **G6: no attack before it is built.** Answer: not as proposed. An
  attack belongs to 1.4.0 in any case: a reviewer on another model
  attacks `--yes` with the rest of 1.4.0 before its release, as the
  attack before 1.2.0 did. The agent had proposed none, since the
  option changes no byte of an approval.

<!-- answered: maintainer, 2026-12-29 -->
- **G5: what is noted for the enterprise version.** Answer: the
  second reviewer (Q13) is no matter of the enterprise version; it
  is there in the open-source project already. What stays noted for
  stage 3 is the landing without a merge commit, as G5 says.

<!-- answered: maintainer, 2026-12-30 -->
- **H1: what `init` writes for the sandbox.** Answer: as proposed,
  `init` writes the settings file. The maintainer
  answered on 2026-12-29 that the check stays `srt -- <check>`
  without a settings file, since which paths a check may read and
  write is the project's to say (`docs/init.md`). The review shows
  what that answer costs, which was not known then: without
  settings no check can write anything. So it is asked again.
  Proposed: `init`
  writes `.synapse/sandbox.json` beside the two files, with the
  merge result readable and writable, the home directory not
  readable and no network, and the check as `srt --settings
  .synapse/sandbox.json -- <check>`. The root then holds three
  files, and the file is a security path of the adopting project
  from its first commit. The other ways: `init` stays, and the
  documents bring a settings file to copy and an entry in
  `docs/troubleshooting.md` for "Read-only file system"; or `init`
  refuses a check that it cannot run once in the sandbox it writes.

<!-- answered: maintainer, 2026-12-30 -->
- **H5: the sign-off.** Answer: as proposed, no sign-off is asked. Proposed: `CONTRIBUTING.md` holds, no
  sign-off is asked, and `VISION.md` is brought in line. The other
  way: the Developer Certificate of Origin is asked of a person,
  as `VISION.md` says, and `CONTRIBUTING.md` and the job say so; an
  agent sets none either way (`AGENTS.md`).

<!-- answered: maintainer, 2026-12-30 -->
- **H7: two maintainers, and either is enough.** Answer: as
  proposed, nothing in 1.4.0. Today a rule file
  that names two people with roles asks four eyes of every change
  (F1, Q5). A project with two maintainers
  who each merge alone cannot say so. Proposed: nothing in 1.4.0;
  it changes what counts as a valid approval and is a candidate
  with a plan and an attack of its own, after G3. The other way:
  planned now, as a setting of the rule file that turns four eyes
  off.

<!-- answered: maintainer, 2026-12-30 -->
- **J2: a word of the check that names `.synapse` itself.**
  Answer: not as proposed. The directory comes from the approved
  target alone, as a file does: `approve` copies it beside the
  merge result and hands that copy to the check. The agent had
  proposed that the word passes as in 1.3.0 and names the directory
  of the merge result, which the branch fills; the other way was
  that it stops the check, which locks a line with
  `--exclude-dir=.synapse` at the update.

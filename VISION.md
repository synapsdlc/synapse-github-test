---
id: VISION
version: 2
status: approved by the product owner on 2026-12-27; version 2 changes the line on contributions, as the product owner answered on 2026-12-30
title: Product vision synapSDLC
owner: triplem
created: 2026-12-26
---

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/synapsdlc-logo-dark.png">
  <img src="assets/synapsdlc-logo.png" alt="synapSDLC – Intelligent Software Lifecycle" width="420">
</picture>

# Product vision synapSDLC

## Core statement

> **synapSDLC lets AI agents build software without people losing control or traceability.**

**Rule of precedence:** In every conflict of goals, control and traceability come before speed and comfort.

The tool is called `synapse`. It connects person, agent, Git and forge like a synapse: as a thin switching point, not as a platform of its own.

## Principles

1. **One path without a break.** synapSDLC starts with the single developer on their own machine and carries without rebuilding into the enterprise. File format, checks and record stay the same across all stages; only connections are added.
2. **As simple as possible.** synapSDLC rebuilds nothing that Git, the forge or the harness can already do. There is no server and no database of its own as long as a stage does not demonstrably fail without one. Its own interface is the console of synapse: in stage 2 locally on one's own machine, in stage 3 as a server of an organisation, both supporting; in stage 4 it becomes the multi-tenant, central interface for all stakeholders. Approvals stay signatures of people, verifiable from Git, at every stage; whether the console takes approvals is decided in stage 3. Getting started works without configuration, with sensible defaults. The one exception is decided on purpose: synapse knows no single build tool, so the project names the command that checks it and, if it wants one, the sandbox that command runs in. Every additional complexity needs a reason.
3. **Frugal.** All building blocks run with few resources. External dependencies are named explicitly per stage, marked as required or optional, and replaceable.
4. **Open in every respect.** synapSDLC and all its building blocks are open source. The only exception is the given harness of the first stage (Claude Code); from stage 2 on there is an open-source harness with a free choice of model. No check may rest on the peculiarities of a harness.
5. **Maturity is a shortcut.** A high maturity in DevOps and DevSecOps makes the start easy. Those who are not that far yet still get in and are led there step by step.
6. **Learn from mistakes.** Every mistake that shows in a check, in review or in operation, or that causes rework, is a reason to catch it earlier in future: where possible with a test or a check in the build, otherwise with a rule for agents or an ADR. The agent proposes the lesson, a person approves it like any other change. synapSDLC learns in the repository, traceably and independent of the harness, not in a hidden memory and not by training a model.

## Benefits

synapSDLC makes AI-assisted development trustworthy, traceable and simple, without introducing a new platform:

- **Control:** Every merge carries the signed approval of a person in their role; neither an agent nor a rule approves.
- **Evidence on the side:** Every change carries its reason, approval, check result, harness and model, in the Git history, without extra work. This is the basis for audits under NIS2 and ISO.
- **Quality before speed:** Checks on the checked state, small increments and acceptance tests before the code catch what AI gets wrong faster, such as invented dependencies. Every mistake that slips through anyway becomes a test, a check or a rule.
- **No sprawl, no lock-in:** One process for all harnesses and forges, fully open source; export means cloning.
- **Minimal effort:** one program, no server until stage 3; from stage 2 on the existing forge and the local console are the interface, from stage 4 the central console.

synapSDLC promises no blanket acceleration: approvals cost time, the gain lies in less rework and more trust. Benefits per stakeholder and stage, the comparison with alternatives and measuring without telemetry are kept beside the product, in the context repository.

## For whom

| Stage | Audience |
| --- | --- |
| 1 | Single developers who work locally with Claude Code |
| 2 | OSS projects with several participants on a forge, by default Forgejo or Codeberg, including roles without terminal skills |
| 3 | Enterprises with central sign-in, central policies and audit duties |
| 4 | Organisations with many teams and tenants that want one central interface for all stakeholders |

## The SDLC, its stakeholders and the role of AI

The software development life cycle (SDLC) describes the way of software from the idea to operation: planning, analysis, design, implementation, test, delivery and maintenance. In agile and DevOps models these phases run in short loops per increment. synapSDLC groups them into seven phases and covers the SDLC from planning to the release. Deployment and operation lie outside.

| Phase | Stakeholders | Where AI supports | What stays with people |
| --- | --- | --- | --- |
| 1 Planning | Product owner, requirements engineer, client | gather ideas and feedback, draft intents, ask questions, propose acceptance criteria | goal, priority, approval of the intent |
| 2 Design | Software architect, UX designer, security | draft spec, ADRs and wireframes, compare alternatives | approval of the spec |
| 3 Plan | Software architect | cut into small increments | approval of the plan |
| 4 Implementation | Developer | write code and tests, improve the touched code | start the agent in their session; it works in a clone of its own and hands over its branch, then the person takes over |
| 5 Review | Test engineer, code reviewer | derive acceptance tests, analyse failures, automatic review | acceptance and human review |
| 6 Integration | Maintainer | assemble the evidence chain | approval of the merge |
| 7 Release | Maintainer | assemble release notes and SBOM | approval of the release |
| Across | Auditor, administration | evaluate the record, map evidence | audit verdict, configuration |

![The seven phases and their gates](assets/synapsdlc-phases.svg)

**People take part in two ways (human-on-the-loop).** **In every phase** they work in dialogue with the agent: they explain, answer its questions and steer. Bundled skills make the agent ask instead of assume. **At the end of the phase** they decide at a gate: H1 approve the intent, H2 approve the spec, H3 approve the plan, H5 review and accept the acceptance tests, H6 approve the merge, H7 approve the release. H4 is no gate but the start of the implementation: the agent works in the person's session, in the harness the person chose, and hands its branch over; the person watches it and can step in or stop it at any time. synapse itself runs no agent. Approvals block until a person has decided, and they are signed and bound to the exact content.

**Small items** do not need six gates. In the profile "small", planning, design and plan become one approval, review and integration a second; acceptance criteria, dialogue and checks remain. If an item grows too large or changes interfaces, `synapse check` refuses the small profile and names the steps to the full one, which the person takes; changes with a particular risk need the responsible role in every profile.

One person can hold several roles; the agent holds none. The roles each gate needs are in the rule files of the repository.

**The seven phases are the reference workflow, not the core.** What synapse itself guarantees is one thing: a change reaches the target only with the signatures of people who hold the roles its paths need, and anyone can check that from a clone. The workflow, its phases, profiles and skills, lies in the repository as a definition with pinned programs and can be replaced by another, such as Spec Kit or OpenSpec; each maps its phases to the guarantee through the rules of paths and roles.

**Guideline:** AI does the work, people decide. AI amplifies what is there; that is why synapSDLC binds every run to checks, small increments and approvals.

![The way of a change in lanes: person, agent, synapse, forge](assets/synapsdlc-lanes.svg)

## Stages

The direction, not the scope in detail. The plan is in `ROADMAP.md`.

### Stage 1: single developer with Claude Code

- `synapse` is a single program without a service. Intent, spec and plan lie as files in the repository; Claude Code works them out with the skills of the reference workflow.
- The check of a change is one command the project names. It can run in a sandbox, such as srt or Podman: without the person's home directory and keys, with the network only to the hosts the build needs.
- The agent implements in a clone of its own, in the sandbox of its harness, and hands its branch over; the sandbox is the boundary of what an agent can reach. synapse runs no agent.
- Approvals are signatures of people, bound to the exact content and carried by the Git history. The record is the Git history.
- Checking is one command, the build of the project, locally as in CI; the merge succeeds only with green checks and by people in the necessary roles.
- Agent commits are marked; gaps around `synapse` are shown openly.
- A release at gate H7 is approved by a person and backed by the evidence of the merges since the previous release, which `synapse verify` checks; the project's own tools build it.
- After a mistake or rework the agent evaluates the history with a skill and proposes a lesson.

### Stage 2: OSS projects with a forge

- The forge is the interface: issues, pull requests and reviews. Developers approve with their own key and the forge merges; approvals by people without a terminal follow in stage 3. Beside it the local console of synapse: what waits for the person, items with their gates, ledger and flow.
- Branch protection and `synapse check` as a required check enforce the separation of duties technically.
- Agents hold no signing key and no role; people approve what an agent wrote. A second, open-source harness allows free and local models.
- Findings from reviews and from operation come back as issues and become lessons.

### Stage 3: enterprise

- Sign-in through the existing identity provider, connected to the forge.
- The console as a server of the organisation with its projects, supporting as in stage 2; tenants come only with stage 4: what waits for whom, items, ledger and flow.
- People without a terminal approve with a key of their own; how, and whether in the console, is decided in stage 3.
- Central policies that all projects inherit; changes only with the approval of security. Lessons that hold for all projects become central policies.
- Optionally a central model gateway. An organisation-wide evidence report, later mapped to the controls of the frameworks.
- For financial entities under DORA: an emergency path that still needs a person's signature before the merge, statements on fallback and security impact per change, figures on lead time and failure rate, and an exit strategy for the provider of the harness.

### Stage 4: platform

- The console becomes the central interface for all stakeholders, multi-tenant: tenants for teams and organisations with their projects, people and roles; data, runs, builds and costs separated per tenant.
- Sign-in by single sign-on per tenant through its identity provider (such as Entra ID); in stage 3 already for the server of the organisation.
- Approvals are allowed in the interface and stay signed by the approving person with their own key, bound to the exact content, as on the forge.
- A Kanban board for intents and backlog: from intake through the gates to the merge, with the reviews on every card.

## Traceability and frameworks

**Design principle from stage 1:** Approvals are signed and bound to the exact content, every approval names its role, every commit belongs to a person or an agent run, and the record can be exported without loss.

| Level | Frameworks |
| --- | --- |
| Law and standards | NIS2, Cyber Resilience Act, GDPR, EU AI Act, DORA (Regulation (EU) 2022/2554, for financial entities in stage 3), ISO/IEC 27001, ISO/IEC 42001, NIST SSDF (SP 800-218 and 218A) |
| Maturity and supply-chain models | OWASP DSOMM, OWASP SAMM, SLSA, OpenSSF Scorecard |

NIS2 and ISO/IEC 27001 oblige not the factory but the organisation that uses it. Auditors ask above all for **completeness** (every change on the main branch came through the factory, or the gap is shown), **attribution** (reason, approval by a person in their role, check results, producing harness and model) and **immutability**. The management decision, risk analysis, supplier assessment, MFA and incident reporting stay the task of the organisation. Which controls synapse supports, with the evidence it leaves, is a document beside the product, in the context repository.

synapSDLC supports controls but certifies nothing and gives no legal advice.

## Openness

- **Licence:** Apache-2.0.
- **Contributions:** no CLA, and no sign-off is asked (`CONTRIBUTING.md`). Agents set no `Signed-off-by`; their contributions carry `Assisted-by` with harness and model.
- **Flowing back:** Lessons that concern synapSDLC itself come back to the project as an issue or contribution, voluntarily and without telemetry.
- **Connections:** Forgejo first; further forges only through the general building blocks every forge has (pull request, review, branch protection, required check, CI runner).

## Success

Measured by trust, without telemetry, from the Git history alone:

- No merge without approval.
- No way around `synapse` stays undetected.
- The share of changes with a complete evidence chain from intent to the release.
- Less rework: the share of reverted or reworked changes falls.

## What synapSDLC is not

1. **No dark factory.** Every merge carries the signed approval of a person in their role. A machine may sort, summarise, check and block changes, never approve them: neither an agent nor a rule nor a key of an organisation approves.
2. **No certification and no legal advice.** synapSDLC is no certificate of ISO or of any other body and replaces none; it supports the controls an audit asks for.
3. **No model of its own and no model hosting.**
4. **No telemetry.** synapSDLC sends no usage data to us or to anybody else. Logging is something else: a project may keep logs for itself, also of prompts, where it wants them.
5. **No open core.** synapSDLC is open source and free as in speech, all of it.
6. **No deployment.**

## On the shoulders of giants

synapSDLC adopts proven patterns and acknowledges where they come from:

- **Addy Osmani:** the distinction of loop, harness and factory; the merge stays human.
- **Matt Pocock:** separate services, tasks and runs, and three brakes before every merge.
- **Open Software Factory:** green must be earned; "not readable" is never success.
- **AWS AI-DLC and GitHub Spec Kit:** approval points per phase and project-wide rules before the first run.
- **Linux kernel:** `Assisted-by` instead of `Signed-off-by` for agents.
- **OWASP DSOMM:** DevSecOps maturity as the measure for the start.
- **DORA:** AI as an amplifier; small steps and strong version control.
- **Lean and Google SRE:** evaluate mistakes without blame and remove them at the source (poka-yoke, postmortem).

## Changes

The vision is versioned. Every change is a new version with the approval of the product owner.

- Version 1 (approved 2026-12-27). The two diagrams were added on 2026-12-28; they show what the text says and change nothing of it.

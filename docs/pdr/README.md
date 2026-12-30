# Product decision records

A product decision record (PDR) states one thing the product does or
promises, and when it is done. Technical choices that are hard to
reverse are ADRs, in `docs/adr/`.

Both have one form: a title with the number, then `Status`, `Context`,
`Decision`, `Consequences`. A PDR adds `Done when`, its acceptance
criteria. Status is `proposed`, `approved <date>` or `replaced by
<number>`; an approved record says so when it holds choices that are
still open and marked. The maintainer approves a record by approving
the change that sets its status.

| PDR | Decision |
|---|---|
| 0001 | The guarantee and what stays outside the core |
| 0002 | Approvals by hand until `approve` exists |
| 0003 | `verify` |
| 0004 | `approve` |
| 0005 | `init` |
| 0006 | `check` and the CI job |
| 0007 | The forge guide and the test on Forgejo |
| 0008 | The project governs itself |
| 0009 | The documents and release 1.0.0 |
| 0010 | The check without the signature |

| ADR | Decision |
|---|---|
| 0001 | The form of an approval |
| 0002 | The merge, the paths of a change and the rule file |
| 0003 | Keys, the trust root, revocation and repair |
| 0004 | The Go module and what it depends on |
| 0005 | Fixture histories as the test base of `verify` |
| 0006 | The core, its ports and their adapters |
| 0007 | A root with parents |

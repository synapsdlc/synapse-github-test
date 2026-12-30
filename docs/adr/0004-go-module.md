# ADR-0004: The Go module and what it depends on

Status: approved 2026-12-27

## Context

`verify` is the part whose mistakes break the guarantee. Everything
it depends on is part of what has to be trusted.

## Decision

- One module, `javafreedom.org/synapsdlc`, with one program,
  `cmd/synapse`. The judge is a package of its own without input or
  output; the commands are thin around it.
- Git is read through the `git` program and its plumbing commands,
  with replacement refs switched off and without the user's
  configuration. No Git library: objects are read the way Git reads
  them, with its protection against colliding ids (L6).
- The merge, the paths, the walk and the parsing of an approval are
  synapse's own code (M3, A2).

<!-- answered: maintainer, 2026-12-27 -->
- Signatures are written with `ssh-keygen -Y sign`, so that
  ssh-agent and hardware keys work as people have them set up. They
  are verified in Go, by an adapter that uses the standard library
  alone. The experiment of the increment of `verify` decided it:
  - A2 fixes every field of a signature, so the core parses the
    armour itself in any case; what is left for the adapter is to
    build the bytes OpenSSH signs and to call `ed25519.Verify` or
    `ecdsa.Verify`, about sixty lines.
  - `ssh-keygen -Y verify` reads the signers in its own way: it takes
    the first matching line and knows options that P7 refuses. It
    would need the signers and the signature as files, one process
    per approval, and its answer could change with the version of
    OpenSSH.
  - The tests hold the two together: every signature that reaches
    the adapter in a fixture is verified by `ssh-keygen -Y
    check-novalidate` as well, and the test fails where they
    disagree. That covers the four types of key, also signatures of
    the sk types, which the builder writes in software.
  The other way, an adapter around `ssh-keygen`, stays possible
  behind the same port (ADR-0006). A second model reviews this part
  (Q13).

<!-- answered: maintainer, 2026-12-27 -->
- No TOML library: the core reads the rule file with a parser of its
  own for the part of TOML 1.0.0 that a rule file can use, which is
  strings, integers, lists and tables in every spelling. A value of
  another type is refused, as P5 refuses it anyway. The two
  libraries in question, `pelletier/go-toml` and `BurntSushi/toml`,
  read TOML 1.1 in their present versions, which P5 does not allow;
  an older version would be a dependency without maintenance. The
  parser was run once against the cases of the project `toml-test`
  for TOML 1.0.0: it read the 151 valid files of these types to the
  same data, refused the 54 valid files with other types, and refused
  all 475 invalid files. That corpus is not part of the tree; the
  tests of the parser are tables in `internal/core`. The other way,
  one of the libraries behind a port with a rule that allows
  TOML 1.1, the maintainer weighed and did not take: the module
  stays without a dependency.

## Consequences

- `verify` needs an installed Git and names the lowest version it
  was tested with.
- The module depends on nothing but the standard library of Go. A
  dependency that comes later is named in the documents with its
  purpose.
- Git's strict checks of single objects are applied with `git
  hash-object`, which reads no setting of the repository and checks
  an object from Git 2.40 on; `verify` refuses to run with an older
  Git (`docs/verify.md`).

# Contributing

You need Go 1.25 or newer, a C compiler and OR-Tools 9.15; see the
[installation guide](docs/installation.md).

## Before opening a pull request

```bash
make verify
```

This runs the same checks as CI: `gofmt`, `go vet`, the tests with `-race`, and
every example.

Keep commits focused and their messages plain. The project does not use commit
trailers. Add a line to `CHANGELOG.md` for anything a user would notice.

## Conventions

**Nothing should panic or end the program.** CP-SAT ends the whole program when
one of its internal checks fails, so catch bad input in Go first.

**Check that a variable belongs to the model.** CP-SAT sees only a number and
would use the wrong variable without a word. Every method that takes a `Var` goes
through `owns`.

**Never turn on `catch_sigint_signal`.** With it on, Ctrl-C crashes the program.

**Do not trust a zero in a reply.** CP-SAT leaves numbers it has not worked out
at 0.

## Generated code

The code in `internal/` comes from two files in the OR-Tools `v9.15` tag,
`ortools/sat/cp_model.proto` and `ortools/sat/sat_parameters.proto`. To generate
it again, install `protoc` and `protoc-gen-go`, put both files in an empty folder,
and run this there:

```bash
M=github.com/egoisutolabs/cpsatgo
protoc -I. --go_out=<this repo> --go_opt=module=$M \
  --go_opt=Mcp_model.proto=$M/internal/cpmodel \
  --go_opt=Msat_parameters.proto=$M/internal/satparameters \
  cp_model.proto sat_parameters.proto
```

When the OR-Tools version changes, also update the CI file, the README and the
installation guide.

## Releases

Releases are tagged from `main` once CI is green.

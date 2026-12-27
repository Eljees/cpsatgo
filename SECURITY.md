# Security policy

## Supported versions

cpsatgo is before v1.0.0. Security problems are fixed only in the latest
release.

## Report a vulnerability

Do not open a public issue for a security problem.

1. Go to the [Security tab](https://github.com/egoisutolabs/cpsatgo/security)
   of the repository.
2. Select **Report a vulnerability**.
3. Include the cpsatgo and OR-Tools versions, the output of `go version`, and a
   program that shows the problem.

GitHub sends the report only to the maintainers. Do not disclose the problem in
public before an advisory is published.

## Scope

A model that makes cpsatgo read or write memory it should not, or that ends the
whole program, is a security problem. A model that is slow or uses a lot of
memory is not: set `Options.TimeLimit`, and limit the size of models you accept
from others.

Report problems in CP-SAT itself to
[OR-Tools](https://github.com/google/or-tools).

# Installation

Building a program that uses cpsatgo needs three things:

| Requirement | Notes |
| --- | --- |
| Go 1.25 or newer | `go version` |
| A C compiler | Xcode Command Line Tools on macOS, `gcc` or `build-essential` on Linux |
| OR-Tools 9.15, library and headers | Not bundled. See below |

A program you build uses the OR-Tools that is installed where it runs.

## macOS

```bash
brew install or-tools
go get github.com/egoisutolabs/cpsatgo/cpsat
```

Homebrew's folders are found without any settings.

## Linux

Download the C++ file for your system from the
[OR-Tools 9.15 release](https://github.com/google/or-tools/releases/tag/v9.15).
On Ubuntu 24.04:

```bash
curl -fLO https://github.com/google/or-tools/releases/download/v9.15/or-tools_amd64_ubuntu-24.04_cpp_v9.15.6755.tar.gz
sudo mkdir -p /opt/or-tools
sudo tar -xzf or-tools_amd64_ubuntu-24.04_cpp_v9.15.6755.tar.gz -C /opt/or-tools --strip-components=1
```

Then set the location as described next, and run `go get` as above.

## OR-Tools in another location

Go reads these when it builds, so set them in the shell that runs `go build`,
`go test` or `go run`:

```bash
export CGO_CFLAGS="-I/opt/or-tools/include"
export CGO_LDFLAGS="-L/opt/or-tools/lib -Wl,-rpath,/opt/or-tools/lib"
```

The `-rpath` part records the folder in your program, so that it finds the
library when it runs.

## Check that it works

```bash
go test github.com/egoisutolabs/cpsatgo/cpsat
```

## Build errors

**`'ortools/sat/c_api/cp_solver_c.h' file not found`**
OR-Tools is not installed, or it is in another location and `CGO_CFLAGS` is not
set.

**`library 'ortools' not found`** or **`cannot find -lortools`**
The same for `CGO_LDFLAGS`.

**`Solve undefined (type *cpsat.Model has no field or method Solve)`**
cgo is off. This happens when `CGO_ENABLED=0` is set, when Go finds no C
compiler, and when you build for another system.

**`Library not loaded`** or **`error while loading shared libraries`**
The program was built but cannot find OR-Tools when it runs. Add the `-rpath`
part and build again.

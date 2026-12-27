# `make verify` is the full verification gate: the same checks CI runs.
#
# Needs OR-Tools 9.15. If it is not from Homebrew, point cgo at it first; see
# docs/installation.md.
.PHONY: verify fmt-check vet test examples

verify: fmt-check vet test examples

fmt-check:
	@unformatted="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$unformatted" ]; then echo "These files need gofmt:"; echo "$$unformatted"; exit 1; fi

vet:
	go vet ./...

test:
	go test -race ./...

# Each example checks its own answer and exits nonzero if it is wrong.
examples:
	@for d in examples/*/; do echo "$$d"; go run "./$$d" > /dev/null || exit 1; done

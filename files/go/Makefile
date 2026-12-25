.PHONY: setup hooks check repo-rules fmt lint test test-tools crap mutate vuln

# Pure packages where a silent wrong answer costs most, such as ./internal/pricing. May be empty.
MUTATE ?=
# Folders the CRAP score covers.
CRAP_DIRS := <<FILL: folders with Go code, such as internal cmd, but not tools>>

# Tools live in bin/ of this clone, one folder per version. Nothing on PATH is used,
# and a missing tool installs itself. This is the only place with tool versions.
LINT := bin/golangci-lint-v2.12.2/golangci-lint
GREMLINS := bin/gremlins-v0.6.0/gremlins

$(LINT):
	GOBIN=$(CURDIR)/$(@D) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2

$(GREMLINS):
	GOBIN=$(CURDIR)/$(@D) go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0

setup: hooks $(LINT) $(GREMLINS) ## optional: installs everything up front

hooks:
	@git config core.hooksPath .githooks

check: hooks ## the gate: pre-commit and CI run this
	@$(MAKE) -j3 repo-rules lint test-tools crap

repo-rules: ## docs, workflows and gate names match the repo
	@python3 tools/check-repo.py

fmt: $(LINT)
	$(LINT) fmt

lint: $(LINT)
	$(LINT) run ./...

test:
	go test -race -coverprofile=cover.out ./...

test-tools:
	go test -C tools/crap ./...

# shortcut: scores unreachable code too, pass -dead once cmd/ has a main package.
crap: test
	go build -C tools/crap -o ../../bin/crap .
	./bin/crap -coverage cover.out $(CRAP_DIRS)

# -count=1: gremlins derives its timeout from this run, a cached one makes every mutant time out.
mutate: $(GREMLINS)
	@[ -n "$(strip $(MUTATE))" ] || echo "MUTATE is empty: nothing was mutation tested"
	@set -e; for p in $(MUTATE); do \
		GOFLAGS=-count=1 $(GREMLINS) unleash -o mutation.json $$p; \
		if grep -q '"TIMED OUT"' mutation.json; then echo "$$p: mutants timed out and were not scored, rerun on an idle machine"; exit 1; fi; \
	done

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

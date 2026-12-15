---
name: how to run tests
description: Per-module, full-repository, lint, and pre-commit commands for the multi-module repository
updated: 2026-08-23
---

# How to run tests

RPG Toolkit has independent Go module roots and no root `go.mod`. A root-level
`go test ./...` is therefore not a repository test. If you need the current
module census, discover it from tracked `go.mod` files instead of prose:

```bash
find . -name go.mod -type f -not -path './vendor/*' | sort
```

Run the owning module first, then use the Makefile's module discovery when a
full sweep is required.

## Owning module

From the repository root:

```bash
cd rulebooks/dnd5e       # replace with the module you changed
go test -race ./...
golangci-lint run ./...
```

For a D&D 5e monster contribution, use the more focused commands and round-trip
acceptance in [Add a D&D 5e monster](add-a-dnd5e-monster.md) before the full
rulebook command.

Other examples:

```bash
cd core && go test -race ./...
cd events && go test -race ./...
cd rulebooks/dnd5e/encounter && go test -race ./...
cd rulebooks/dnd5e/resolution && go test -race ./...
cd rulebooks/dnd5e/session && go test -race ./...
cd tools/spatial && go test -race ./...
cd play/clock && go test -race ./...
```

Each `cd` above starts from the repository root; run them as separate commands or
return to the root between them.

## The testify suite pattern

Test organization uses `suite.Suite`:

```go
type ServiceTestSuite struct {
    suite.Suite
    service  *Service
    mockDep  *MockDependency
    testData *TestData
}

// SetupTest runs before EACH test function — establish mocks here
func (s *ServiceTestSuite) SetupTest() {
    s.mockDep = NewMockDependency(s.T())
    s.service = NewService(&ServiceConfig{Dependency: s.mockDep})
    s.testData = createTestData()
}

// SetupSubTest runs before EACH s.Run() — reset test data here
func (s *ServiceTestSuite) SetupSubTest() {
    s.testData = createTestData()
}

func TestServiceSuite(t *testing.T) {
    suite.Run(t, new(ServiceTestSuite))
}
```

- Use `s.Run()` for subtests; keep bodies arrange/act/assert
- Use `s.Assert()` / `s.Require()`; check errors with `s.Require().NoError(err)`

## All modules

The Makefile discovers every tracked `go.mod`:

```bash
make test-all       # go test -race ./... in every module
make lint-all       # golangci-lint in every module
make fmt-all        # writes formatting changes across all Go source
make mod-tidy       # writes dependency changes in every module
```

Use the writing targets (`fmt-all`, `mod-tidy`) deliberately and inspect the
diff. A scoped change should not commit unrelated module churn.

## What CI runs

[CI Optimized](../../.github/workflows/ci-optimized.yml) checks changed Go
modules on pull requests targeting `main` and pushes to `main`. A `.go` file,
`go.mod`, or `go.sum` selects its nearest module; a change to a module's
`.github/testbudget/` allowlist selects that module too. On a push, CI considers
the whole push when its previous tip is available and is an ancestor, or just
the last commit otherwise. Modules pin sibling versions, so CI rechecks the
merged result without retesting unchanged modules. An ordinary docs-only change
skips the module jobs; the repository-wide script checks still run.

Changes to the lint config, the pinned linter version, workflows, the root
`Makefile`, or `scripts/` check all modules on either event. A pull request
with the `full-check` label or a manual dispatch from `main` also checks all
modules. Both test jobs use the race detector and give each Go test binary
25 minutes.

## D&D 5e integration tests

From `rulebooks/dnd5e`:

```bash
go test -race ./integration/...
```

These tests exercise complete rulebook flows for the currently covered classes.
They do not replace package-level tests for a new rule or content loader.

## Pre-commit gates

Run the required repository target from the root:

```bash
make pre-commit
```

The target currently formats, tidies, lints, and tests **Core and Events only**;
it does not validate all modules. Always run owning-module tests/lint too.

There is a known main-branch defect in its Core coverage extraction
([#769](https://github.com/KirkDiggler/rpg-toolkit/issues/769)): the target can
leak `go test` package output into the numeric `bc` comparison and fail even when
tests/lint pass. Record that exact failure and the successful owning-module
evidence; do not bypass hooks or claim the target passed.

The installed `.githooks/pre-commit` script is different from the Make target.
It inspects staged `.go` files, discovers their owning modules, and runs
formatting, `go mod tidy` and the linter on only those changed packages. It does
not run tests; run them yourself with the commands on this page. See
[what CI runs](#what-ci-runs) for module selection. `make pre-commit` remains
the by-choice check for Core and Events. With no staged Go files (for example, a documentation-
only commit), it exits successfully after reporting that fact.

## Formatting, dependency, and diff checks

For a changed Go module:

```bash
cd <module>
gofmt -w <changed-go-files>
go mod tidy
git diff --exit-code -- go.mod go.sum   # omit --exit-code if dependency changes are intentional
```

From the repository root:

```bash
git diff --check
```

Never commit a local `replace` directive. See
[Fix `go.mod` replace directives](fix-go-mod-replace-directives.md).

## Documentation checks

There is currently no dedicated Markdown or link-check Make target. For a docs
change:

- run `git diff --check`;
- resolve every repository-relative link from the Markdown file containing it;
- check any new external URLs;
- report the method used rather than naming a nonexistent repository check.

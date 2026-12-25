# Go

| Gate | In | Fails when |
|---|---|---|
| lint | `make check` | golangci-lint finds something, or a function is above complexity 15 |
| test | `make check` | a test fails or races |
| CRAP | `make check` | a complex function has too few tests (score above 30) |
| mutate | CI, and by hand | a change to the code in `MUTATE` packages is not noticed by a test |
| vuln | CI | a known vulnerability is reachable |

Tools install themselves into `bin/`, one folder per version. The Makefile is the only place with versions.

- **Versions:** golangci-lint must support the Go version. If local Go is newer than the pinned linter supports, it fails with "could not import" errors: raise the linter's version in the Makefile, both in the path and in the install line. CI uses the same Go minor version as `go.mod`.
- **`CRAP_DIRS`:** the folders with this module's code, without `tools`. Generated code will score badly, keep it in a folder of its own.
- **`MUTATE`:** start with one pure, well tested package where a silent wrong answer costs most, such as prices or permissions. Leave it empty when there is none yet. `CI` still shows the job as green then, and its log says nothing was tested.
- **`depguard`:** replace the example with real boundaries, for example that only one package talks to the database or starts subprocesses.
- **More than one module:** `make check` covers the one in the top folder. Add a line per extra module.
- **`go-packages`:** the module path is a blank in `internal/repo/imports_test.go`. Add one table row per package under `internal/` and `cmd/` before running it. Package names are lowercase letters only in the last column.

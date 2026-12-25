# Architecture

## Packages

`internal/repo` compares every import with this table, so change the table first. The last column lists only allowed packages: any name in backticks there is allowed. It also accepts "standard library only" and "all of them".

| Package | Job | May import |
|---|---|---|
| `internal/repo` | tests that keep this table true | standard library only |
<<FILL: one row per package under internal/ and cmd/>>

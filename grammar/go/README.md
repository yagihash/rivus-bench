# grammar/go

Lists every syntax kind of `go/ast` (exported struct types with a `Pos` method,
i.e. `ast.Node` implementations) from the toolchain, stdlib only.

    go run ./grammar/go > grammar/go/kinds.txt

`kinds.txt` is committed; `go test ./grammar/go` fails when it no longer
matches the toolchain's output.

## operators.txt

    go run ./grammar/go -operators > grammar/go/operators.txt

One line per form of `BranchStmt` that Go accepts: `BranchStmt <keyword>` or
`BranchStmt <keyword>:label`. For every keyword of `go/token` and with and
without a label, the lister parses and type-checks a one-statement program and
keeps the form when the node is a `BranchStmt` of that keyword and label
presence. The table has one `split: machine` row per line (`break`,
`break-label`, ...); `check-grammar` fails when they differ.

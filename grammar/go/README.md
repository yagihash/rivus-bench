# grammar/go

Lists every syntax kind of `go/ast` (exported struct types with a `Pos` method,
i.e. `ast.Node` implementations) from the toolchain, stdlib only.

    go run ./grammar/go > grammar/go/kinds.txt

`kinds.txt` is committed; `go test ./grammar/go` fails when it no longer
matches the toolchain's output.

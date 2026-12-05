# grammar/rust

Lists the grammar productions of the Rust Reference that ships with the toolchain
(the `rust-docs` component, `$(rustc --print sysroot)/share/doc/rust/html/reference/`),
as `Chapter.Production`, sorted and de-duplicated, one per line. Stdlib only.

```sh
export PATH=/opt/homebrew/opt/rustup/bin:$PATH   # if rustup is not on PATH
go run ./grammar/rust > grammar/rust/kinds.txt
```

`-operators` prints instead the variants of the productions split by machine (`<Kind> <lexeme>`,
`operators.txt`, DESIGN.md §1.3), from the alternatives of their right-hand sides; `split.go` lists which productions.

`-reference <dir>` reads another Reference directory. `kinds.txt` is committed;
`go test ./grammar/rust` fails when it no longer matches the toolchain's Reference
(and skips that check when `rust-docs` is not installed).

The list comes from the toolchain selected by `/rust-toolchain.toml` (`1.100.0`, rustc 1.100.0
(0ef1bc386 2026-11-09) when `kinds.txt` was generated); a different Reference changes `kinds.txt`.

- `Chapter` is the chapter's HTML path below the Reference without `.html`
  (`expressions/loop-expr`).
- `print.html` (every chapter in one page) and `grammar.html` (the summary, ids
  `grammar-summary-…`) repeat the chapters' productions and are skipped.
- The lister fails when it finds no production (the Reference's format changed).

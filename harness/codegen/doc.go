// Package codegen is the codegen set (G29): code made by the language's own generators and macros, as fixtures with a flow and its control.
// The generated thing sits between a source and a sink that are written by hand (`let s = source(); <generated thing>; sink(...)`), so
// that a tool must follow the value through the generated code, or through the macro that stands for it.
//
// The set is written in one table per shape, templates/<lang>/codegen/<shape>.json (Table), with a variant for each mechanism (Variant):
//
//	Go    generate-func, generate-method : a <name>_gen.go that `go generate` writes
//	Dart  part-fn, part-mixin            : a `part 'fixture.g.dart';` file that a generator would write
//	Rust  macro-rules, macro-item, macro-collapse, derive : macro_rules! in fixture.rs, or a derive of the pm/ crate of the fixture
//
// `table` is a shape (a generated const name table with an index) and not a mechanism: in Go and Dart it is generated through the same
// mechanisms as the others, and in Rust through macro-item and derive.
//
// A fixture is codegen/<lang>/fixtures/<shape>--<mechanism>/: the hand-written file, the generated files and the generator input, all
// committed, so that a change of a table shows in a diff. Generate renders them from the tables (gen.go); the truth is in
// codegen/<lang>/truth/<id>.{flow,calls}.jsonl and codegen/<lang>/_meta.json.
//
// Each fixture has a flow function and a control for each unit: an int and a string (Units); a keyed shape (encode, decode) has a unit for
// each type and each of two constant keys, and its control uses the other key. A row has a `gen` field, the position of the generated
// code (Variant.Mark), which a tool compares like the other positions.
//
// How the take works (take.go): each pair is run once for each source value (truth.FlowSources); the sink of a flow function must change
// with the source, and that of its control must not and must be called. A pair that fails is an error of the table, not truth. The
// position-pair rule (package pairs) holds for the (source, sink) of every row. Calls are resolved in the file of their site, so a call
// in a generated file has its site there. A variant lists its implicit-call kinds (Variant.ImplicitCalls): a listed kind that is not
// observed is allowed, and an implicit call that no listed kind claims fails the take; the check is never loosened.
//
// `source` and `sink` are written by hand: none appears in a transcriber, a pm/ string or a generated file. In Rust, a callee that a derive
// generates has a calls row at the position of the derive's name, from the probe that the pm/ crate writes into the code it emits.
//
// The cells are 66: Rust 30, Dart 18 and Go 18. A mechanism that a language lacks has no cell (docs/SPEC.md §12).
package codegen

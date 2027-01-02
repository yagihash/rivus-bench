// Package library generates the library set, library/<lang>/: flows that pass through a library's public API, where a public function
// reads the source and passes it to another function, which sends it to the sink only when a setting is on. It is modelled on
// harness/codegen and is not an axis: an axis fails on a sink that is never called, and its fixtures are flat directories.
//
// # What the truth means
//
// Who can turn the setting on decides the verdict:
//
//  1. The mains that the analyzer is given are all the uses there are. If one of them reaches the function, the verdict is what the
//     mains do: true when one of them turns the setting on, false when all of them leave it off, although the setting is public.
//  2. A public function that none of these mains reaches has unseen outside users, who may turn the setting on: true.
//  3. A function that no main reaches and nobody outside can import (Go internal/) has no user: false.
//  4. A main in a dependency, a module that is only read because the project requires it, does not count. A main in another module
//     counts when that module is given to the analyzer too (go.work). Calls in tests do not count.
//
// # Fixtures
//
// A fixture is <way>--<placement>: the way is how a caller turns the setting on, and the placement is where the library and its callers
// are. The analyzer is given exactly library/<lang>/fixtures/<id>/:
//
//	go.mod            module examplelib
//	gate/gate.go      the library
//	start/main.go     the given main
//
// The one placement that is generated is `main`: the library and one main, one module, so that rule 1 alone decides. A fixture has
// three units for each type, each with types and functions of its own, and the main has one function for each unit (flowInt, ctrlInt,
// ctrl2Int, ...), which its func main calls once, in order:
//
//	flow    the library, and the calls that turn the setting on      true
//	ctrl    the same library text, and the calls that leave it off   false
//	ctrl2   the calls that turn it on, and the library ignores it    false
//
// A way has one table, templates/<lang>/library/<way>.json (Table): the text of one unit of the library, what makes it ignore the
// setting as one line replacement, and the calls that leave the setting off and that turn it on. In the lines, {F} is the unit's name
// (FlowInt, CtrlInt, Ctrl2Int, FlowString, ...), {T} its type, {SRC} and {SINK} the source and the sink of the type, and {K} a constant
// of it. The plan (PlanFor) lists only the delivered cells.
//
// `harness gen-library -lang go` writes the trees. `harness take-truth -lang go -set library` takes their truth, library/<lang>/truth/<id>.flow.jsonl
// and library/<lang>/_meta.json, by building and running the given main of each fixture (take.go).
// `harness check-grammar -lang go -set library` compares the trees with the truth without running them.
package library

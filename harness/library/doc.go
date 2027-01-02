// Package library generates the library set, library/<lang>/: flows that pass through a library's public API, where what
// opens the flow is a setting that only a caller of the API makes. It is modelled on harness/codegen and is not an axis: an axis fails on
// a sink that is never called, and its fixtures are flat directories.
//
// A fixture is <way>--<placement>: the way is how a caller opens the setting, and the placement is where the library and its visible
// caller are. It is two sibling trees, both committed:
//
//	library/<lang>/fixtures/<id>/   the input of an analyzer, and exactly that:
//	    go.mod                      module examplelib
//	    gate/gate.go                the library
//	    start/main.go               the visible caller, which leaves the setting closed
//	library/<lang>/users/<id>/      the evidence for the truth, not an input:
//	    go.mod                      module exampleuser, which replaces examplelib with the fixture
//	    fixture.go                  the user's calls, which open the setting
//	    main.go                     the driver of the axes set
//
// A tool that is given library/ or the repository root sees the setting opened, and its result does not count.
//
// A way has one table, templates/<lang>/library/<way>.json (Table): the text of one unit of the library, its two controls as one line
// replacement each, and the two callers' calls. In the lines, {F} is the unit's name (FlowInt, CtrlInt, Ctrl2Int, FlowString, ...), {T}
// its type, {SRC} and {SINK} the source and the sink of the type, and {K} a constant of it. Each unit has its own types and functions.
//
// The plan (PlanFor) lists only the delivered cells. The one placement that is generated is `same`: the library and its visible caller
// in one module.
//
// `harness gen-library -lang go` writes the trees. `harness take-truth -lang go -set library` takes their truth, library/<lang>/truth/<id>.flow.jsonl
// and library/<lang>/_meta.json, by running two programs for each fixture: the user's and the visible caller (take.go).
// `harness check-grammar -lang go -set library` compares the trees with the truth without running them.
package library

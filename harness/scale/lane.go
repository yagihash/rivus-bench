package scale

// Lane is what a renderer asks for the names and the two bodies that differ between the int lane and the string lane of one
// language (PLAN §5a). Values live in each language's own file (<lang>.go), none here, so the three language bases do not edit one
// file. It is not a macro language: a renderer writes its structure once and takes these from the lane.
type Lane struct {
	Name   string // "int" or "string": the `type` of the rows and the first part of an id
	Type   string // the language's type name
	Source string // the source function: source or sourceString
	Sink   string // the sink function: sink or sinkString
	Lit    string // a literal of the lane, for a constant
	Zero   string // the zero value
	Prefix string // identifier prefix: "" for the int lane, "s_" for the string lane
	// Step combines a value with a constant (int: x + c; string: x + "c", both operands flow).
	Step func(x, c string) string
	// Cond is the condition on a source of chain's implicit flow (x >= 0; len(x) > 5).
	Cond func(x string) string
}

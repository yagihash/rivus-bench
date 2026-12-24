// Package formula turns the text of a formula into a tree.
package formula

import "github.com/yagihash/rivus-bench/programs/go/sheet/cell"

// Node is a part of a formula.
type Node interface {
	// Refs lists the cells that the node reads.
	Refs() []cell.Ref
}

// Lit is a constant.
type Lit struct {
	Value cell.Value
}

// Cell reads one cell.
type Cell struct {
	Ref cell.Ref
}

// Span reads a range of cells.
type Span struct {
	Range cell.Range
}

// Binary joins two operands by an operator.
type Binary struct {
	Op    string
	Left  Node
	Right Node
}

// Call applies a named function to its arguments.
type Call struct {
	Name string
	Args []Node
}

func (n *Lit) Refs() []cell.Ref {
	return nil
}

func (n *Cell) Refs() []cell.Ref {
	return []cell.Ref{n.Ref}
}

func (n *Span) Refs() []cell.Ref {
	return n.Range.Refs()
}

func (n *Binary) Refs() []cell.Ref {
	refs := n.Left.Refs()
	right := n.Right.Refs()
	return append(refs, right...)
}

func (n *Call) Refs() []cell.Ref {
	var refs []cell.Ref
	for _, a := range n.Args {
		refs = append(refs, a.Refs()...)
	}
	return refs
}

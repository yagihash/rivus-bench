// Package calc computes the value of a formula tree.
package calc

import (
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/formula"
)

// Cells gives the current value of a cell.
type Cells interface {
	At(r cell.Ref) cell.Value
}

// Eval computes a node against the cells.
func Eval(n formula.Node, cells Cells) cell.Value {
	switch x := n.(type) {
	case *formula.Lit:
		return x.Value
	case *formula.Cell:
		return cells.At(x.Ref)
	case *formula.Binary:
		left := Eval(x.Left, cells)
		right := Eval(x.Right, cells)
		return binary(x.Op, left, right)
	case *formula.Call:
		return call(x, cells)
	}
	return cell.Fail("range outside a function")
}

func call(c *formula.Call, cells Cells) cell.Value {
	fn, ok := functions[c.Name]
	if !ok {
		return cell.Fail("no function " + c.Name)
	}
	var args []cell.Value
	for i := 0; i < len(c.Args); i++ {
		a := c.Args[i]
		if span, isSpan := a.(*formula.Span); isSpan {
			refs := span.Range.Refs()
			for j := 0; j < len(refs); j++ {
				args = append(args, cells.At(refs[j]))
			}
			continue
		}
		args = append(args, Eval(a, cells))
	}
	return fn(args)
}

func binary(op string, left, right cell.Value) cell.Value {
	if left.Kind == cell.Failure {
		return left
	}
	if right.Kind == cell.Failure {
		return right
	}
	if op == "&" {
		head := left.String()
		tail := right.String()
		return cell.Str(head + tail)
	}
	if left.Kind == cell.Text || right.Kind == cell.Text {
		if op == "=" {
			a := left.String()
			b := right.String()
			return truth(a == b)
		}
		return cell.Fail("not a number")
	}
	switch op {
	case "+":
		return cell.Num(left.Num + right.Num)
	case "-":
		return cell.Num(left.Num - right.Num)
	case "*":
		return cell.Num(left.Num * right.Num)
	case "/":
		if right.Num == 0 {
			return cell.Fail("divide by zero")
		}
		return cell.Num(left.Num / right.Num)
	case "<":
		return truth(left.Num < right.Num)
	case ">":
		return truth(left.Num > right.Num)
	}
	return truth(left.Num == right.Num)
}

func truth(b bool) cell.Value {
	if b {
		return cell.Num(1)
	}
	return cell.Num(0)
}

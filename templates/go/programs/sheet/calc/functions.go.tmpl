package calc

import (
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

// functions is the table of the functions a formula may call.
var functions = map[string]func(args []cell.Value) cell.Value{
	"SUM":   sum,
	"MIN":   least,
	"MAX":   most,
	"AVG":   average,
	"COUNT": count,
	"IF":    choose,
	"UPPER": upper,
	"LEN":   length,
}

func numbers(args []cell.Value) []int {
	var out []int
	for _, a := range args {
		if a.Kind == cell.Number {
			out = append(out, a.Num)
		}
	}
	return out
}

func sum(args []cell.Value) cell.Value {
	total := 0
	for _, n := range numbers(args) {
		total += n
	}
	return cell.Num(total)
}

func least(args []cell.Value) cell.Value {
	ns := numbers(args)
	if len(ns) == 0 {
		return cell.Num(0)
	}
	m := ns[0]
	for _, n := range ns[1:] {
		m = min(m, n)
	}
	return cell.Num(m)
}

func most(args []cell.Value) cell.Value {
	ns := numbers(args)
	if len(ns) == 0 {
		return cell.Num(0)
	}
	m := ns[0]
	for _, n := range ns[1:] {
		m = max(m, n)
	}
	return cell.Num(m)
}

func average(args []cell.Value) cell.Value {
	ns := numbers(args)
	if len(ns) == 0 {
		return cell.Fail("nothing to average")
	}
	total := 0
	for _, n := range ns {
		total += n
	}
	return cell.Num(total / len(ns))
}

func count(args []cell.Value) cell.Value {
	return cell.Num(len(numbers(args)))
}

func choose(args []cell.Value) cell.Value {
	if len(args) != 3 {
		return cell.Fail("IF needs three arguments")
	}
	if args[0].Kind == cell.Number && args[0].Num != 0 {
		return args[1]
	}
	return args[2]
}

func upper(args []cell.Value) cell.Value {
	if len(args) != 1 {
		return cell.Fail("UPPER needs one argument")
	}
	return cell.Str(strings.ToUpper(args[0].String()))
}

func length(args []cell.Value) cell.Value {
	if len(args) != 1 {
		return cell.Fail("LEN needs one argument")
	}
	return cell.Num(len(args[0].String()))
}

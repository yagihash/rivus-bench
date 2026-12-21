package biglib

type Expr0 struct {
	Kind int
	Val  int
	L    *Expr0
	R    *Expr0
}

type Visitor0 interface {
	Lit(v int) int
	Bin(a, b int) int
}

func Accept0(e *Expr0, v Visitor0) int {
	if e == nil {
		return 2
	}
	if e.Kind == 0 {
		return v.Lit(e.Val)
	}
	return v.Bin(Accept0(e.L, v), Accept0(e.R, v))
}

func Pass0(x int) int {
	id := func(v int) int { return v }
	return id(x)
}

func SPass0(x string) string {
	id := func(v string) string { return v }
	return id(x)
}

func Store1(x int) int {
	var st []int
	for len(st) < 2 {
		st = append(st, x)
	}
	return st[len(st)-1]
}

func SStore1(x string) string {
	var st []string
	for len(st) < 2 {
		st = append(st, x)
	}
	return st[len(st)-1]
}

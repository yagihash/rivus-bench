package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"slices"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slices_clone_elem() {rt.P("fixture.go:15:6 flow_slices_clone_elem")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func ctrl_1_slices_clone_elem() {rt.P("fixture.go:23:6 ctrl_1_slices_clone_elem")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func flow_slices_clone_len() {rt.P("fixture.go:31:6 flow_slices_clone_len")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func ctrl_1_slices_clone_len() {rt.P("fixture.go:39:6 ctrl_1_slices_clone_len")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func flow_slices_reverse_elem() {rt.P("fixture.go:47:6 flow_slices_reverse_elem")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_reverse_elem() {rt.P("fixture.go:55:6 ctrl_1_slices_reverse_elem")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_reverse_other() {rt.P("fixture.go:63:6 flow_slices_reverse_other")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_reverse_other() {rt.P("fixture.go:71:6 ctrl_1_slices_reverse_other")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_sort_elem() {rt.P("fixture.go:79:6 flow_slices_sort_elem")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sort_elem() {rt.P("fixture.go:87:6 ctrl_1_slices_sort_elem")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_sort_other() {rt.P("fixture.go:95:6 flow_slices_sort_other")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sort_other() {rt.P("fixture.go:103:6 ctrl_1_slices_sort_other")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_insert_elem() {rt.P("fixture.go:111:6 flow_slices_insert_elem")
	s := sourceString()
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_insert_elem() {rt.P("fixture.go:119:6 ctrl_1_slices_insert_elem")
	s := "c10"
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func flow_slices_delete_elem() {rt.P("fixture.go:127:6 flow_slices_delete_elem")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_elem() {rt.P("fixture.go:135:6 ctrl_1_slices_delete_elem")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_delete_other() {rt.P("fixture.go:143:6 flow_slices_delete_other")
	s := sourceString()
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_other() {rt.P("fixture.go:151:6 ctrl_1_slices_delete_other")
	s := "c10"
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_concat_elem() {rt.P("fixture.go:159:6 flow_slices_concat_elem")
	s := sourceString()
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_concat_elem() {rt.P("fixture.go:166:6 ctrl_1_slices_concat_elem")
	s := "c10"
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func flow_slices_repeat_elem() {rt.P("fixture.go:173:6 flow_slices_repeat_elem")
	s := sourceString()
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_repeat_elem() {rt.P("fixture.go:180:6 ctrl_1_slices_repeat_elem")
	s := "c10"
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func flow_slices_contains_elem() {rt.P("fixture.go:187:6 flow_slices_contains_elem")
	s := sourceString()
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_contains_elem() {rt.P("fixture.go:198:6 ctrl_1_slices_contains_elem")
	s := "c10"
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_index_key() {rt.P("fixture.go:209:6 flow_slices_index_key")
	s := sourceString()
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func ctrl_1_slices_index_key() {rt.P("fixture.go:216:6 ctrl_1_slices_index_key")
	s := "c10"
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func flow_slices_max_elem() {rt.P("fixture.go:223:6 flow_slices_max_elem")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func ctrl_1_slices_max_elem() {rt.P("fixture.go:230:6 ctrl_1_slices_max_elem")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func flow_slices_min_other() {rt.P("fixture.go:237:6 flow_slices_min_other")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func ctrl_1_slices_min_other() {rt.P("fixture.go:244:6 ctrl_1_slices_min_other")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func flow_slices_compare_elem() {rt.P("fixture.go:251:6 flow_slices_compare_elem")
	s := sourceString()
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func ctrl_1_slices_compare_elem() {rt.P("fixture.go:259:6 ctrl_1_slices_compare_elem")
	s := "c10"
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

var flowVariants = map[string]func(){
	"flow_slices_clone_elem": flow_slices_clone_elem,
	"ctrl_1_slices_clone_elem": ctrl_1_slices_clone_elem,
	"flow_slices_clone_len": flow_slices_clone_len,
	"ctrl_1_slices_clone_len": ctrl_1_slices_clone_len,
	"flow_slices_reverse_elem": flow_slices_reverse_elem,
	"ctrl_1_slices_reverse_elem": ctrl_1_slices_reverse_elem,
	"flow_slices_reverse_other": flow_slices_reverse_other,
	"ctrl_1_slices_reverse_other": ctrl_1_slices_reverse_other,
	"flow_slices_sort_elem": flow_slices_sort_elem,
	"ctrl_1_slices_sort_elem": ctrl_1_slices_sort_elem,
	"flow_slices_sort_other": flow_slices_sort_other,
	"ctrl_1_slices_sort_other": ctrl_1_slices_sort_other,
	"flow_slices_insert_elem": flow_slices_insert_elem,
	"ctrl_1_slices_insert_elem": ctrl_1_slices_insert_elem,
	"flow_slices_delete_elem": flow_slices_delete_elem,
	"ctrl_1_slices_delete_elem": ctrl_1_slices_delete_elem,
	"flow_slices_delete_other": flow_slices_delete_other,
	"ctrl_1_slices_delete_other": ctrl_1_slices_delete_other,
	"flow_slices_concat_elem": flow_slices_concat_elem,
	"ctrl_1_slices_concat_elem": ctrl_1_slices_concat_elem,
	"flow_slices_repeat_elem": flow_slices_repeat_elem,
	"ctrl_1_slices_repeat_elem": ctrl_1_slices_repeat_elem,
	"flow_slices_contains_elem": flow_slices_contains_elem,
	"ctrl_1_slices_contains_elem": ctrl_1_slices_contains_elem,
	"flow_slices_index_key": flow_slices_index_key,
	"ctrl_1_slices_index_key": ctrl_1_slices_index_key,
	"flow_slices_max_elem": flow_slices_max_elem,
	"ctrl_1_slices_max_elem": ctrl_1_slices_max_elem,
	"flow_slices_min_other": flow_slices_min_other,
	"ctrl_1_slices_min_other": ctrl_1_slices_min_other,
	"flow_slices_compare_elem": flow_slices_compare_elem,
	"ctrl_1_slices_compare_elem": ctrl_1_slices_compare_elem,
}

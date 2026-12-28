package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"maps"
	"net/http"
	"slices"
	"sync"
)

func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slices_clone_elem() {rt.P("fixture.go:18:6 flow_slices_clone_elem")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func ctrl_1_slices_clone_elem() {rt.P("fixture.go:26:6 ctrl_1_slices_clone_elem")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func flow_slices_clone_len() {rt.P("fixture.go:34:6 flow_slices_clone_len")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func ctrl_1_slices_clone_len() {rt.P("fixture.go:42:6 ctrl_1_slices_clone_len")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func flow_slices_reverse_elem() {rt.P("fixture.go:50:6 flow_slices_reverse_elem")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_reverse_elem() {rt.P("fixture.go:58:6 ctrl_1_slices_reverse_elem")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_reverse_other() {rt.P("fixture.go:66:6 flow_slices_reverse_other")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_reverse_other() {rt.P("fixture.go:74:6 ctrl_1_slices_reverse_other")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_sort_elem() {rt.P("fixture.go:82:6 flow_slices_sort_elem")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sort_elem() {rt.P("fixture.go:90:6 ctrl_1_slices_sort_elem")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_sort_other() {rt.P("fixture.go:98:6 flow_slices_sort_other")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sort_other() {rt.P("fixture.go:106:6 ctrl_1_slices_sort_other")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_insert_elem() {rt.P("fixture.go:114:6 flow_slices_insert_elem")
	s := sourceString()
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_insert_elem() {rt.P("fixture.go:122:6 ctrl_1_slices_insert_elem")
	s := "c10"
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func flow_slices_delete_elem() {rt.P("fixture.go:130:6 flow_slices_delete_elem")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_elem() {rt.P("fixture.go:138:6 ctrl_1_slices_delete_elem")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_delete_other() {rt.P("fixture.go:146:6 flow_slices_delete_other")
	s := sourceString()
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_other() {rt.P("fixture.go:154:6 ctrl_1_slices_delete_other")
	s := "c10"
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_concat_elem() {rt.P("fixture.go:162:6 flow_slices_concat_elem")
	s := sourceString()
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_concat_elem() {rt.P("fixture.go:169:6 ctrl_1_slices_concat_elem")
	s := "c10"
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func flow_slices_repeat_elem() {rt.P("fixture.go:176:6 flow_slices_repeat_elem")
	s := sourceString()
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_repeat_elem() {rt.P("fixture.go:183:6 ctrl_1_slices_repeat_elem")
	s := "c10"
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func flow_slices_contains_elem() {rt.P("fixture.go:190:6 flow_slices_contains_elem")
	s := sourceString()
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_contains_elem() {rt.P("fixture.go:201:6 ctrl_1_slices_contains_elem")
	s := "c10"
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_index_key() {rt.P("fixture.go:212:6 flow_slices_index_key")
	s := sourceString()
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func ctrl_1_slices_index_key() {rt.P("fixture.go:219:6 ctrl_1_slices_index_key")
	s := "c10"
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func flow_slices_max_elem() {rt.P("fixture.go:226:6 flow_slices_max_elem")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func ctrl_1_slices_max_elem() {rt.P("fixture.go:233:6 ctrl_1_slices_max_elem")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func flow_slices_min_other() {rt.P("fixture.go:240:6 flow_slices_min_other")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func ctrl_1_slices_min_other() {rt.P("fixture.go:247:6 ctrl_1_slices_min_other")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func flow_slices_compare_elem() {rt.P("fixture.go:254:6 flow_slices_compare_elem")
	s := sourceString()
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func ctrl_1_slices_compare_elem() {rt.P("fixture.go:262:6 ctrl_1_slices_compare_elem")
	s := "c10"
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func flow_slices_indexfunc_pass() {rt.P("fixture.go:270:6 flow_slices_indexfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:273:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_pass() {rt.P("fixture.go:280:6 ctrl_1_slices_indexfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:283:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_const() {rt.P("fixture.go:290:6 flow_slices_indexfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:293:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_const() {rt.P("fixture.go:300:6 ctrl_1_slices_indexfunc_const")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:303:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_mod() {rt.P("fixture.go:310:6 flow_slices_indexfunc_mod")
	s := sourceString()
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:314:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_indexfunc_mod() {rt.P("fixture.go:321:6 ctrl_1_slices_indexfunc_mod")
	s := "c10"
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:325:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_containsfunc_pass() {rt.P("fixture.go:332:6 flow_slices_containsfunc_pass")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:335:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_pass() {rt.P("fixture.go:345:6 ctrl_1_slices_containsfunc_pass")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:348:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_const() {rt.P("fixture.go:358:6 flow_slices_containsfunc_const")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:361:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_const() {rt.P("fixture.go:371:6 ctrl_1_slices_containsfunc_const")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:374:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_mod() {rt.P("fixture.go:384:6 flow_slices_containsfunc_mod")
	s := sourceString()
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:388:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_containsfunc_mod() {rt.P("fixture.go:395:6 ctrl_1_slices_containsfunc_mod")
	s := "c10"
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:399:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_deletefunc_pass() {rt.P("fixture.go:406:6 flow_slices_deletefunc_pass")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:409:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_pass() {rt.P("fixture.go:416:6 ctrl_1_slices_deletefunc_pass")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:419:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_deletefunc_const() {rt.P("fixture.go:426:6 flow_slices_deletefunc_const")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:429:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_const() {rt.P("fixture.go:436:6 ctrl_1_slices_deletefunc_const")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:439:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_sortfunc_pass() {rt.P("fixture.go:446:6 flow_slices_sortfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:449:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_pass() {rt.P("fixture.go:458:6 ctrl_1_slices_sortfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:461:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func flow_slices_sortfunc_const() {rt.P("fixture.go:470:6 flow_slices_sortfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:473:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_const() {rt.P("fixture.go:480:6 ctrl_1_slices_sortfunc_const")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:483:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func flow_slices_maxfunc_pass() {rt.P("fixture.go:490:6 flow_slices_maxfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:493:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_pass() {rt.P("fixture.go:501:6 ctrl_1_slices_maxfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:504:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func flow_slices_maxfunc_const() {rt.P("fixture.go:512:6 flow_slices_maxfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:515:26 func-lit")
		return 0
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_const() {rt.P("fixture.go:521:6 ctrl_1_slices_maxfunc_const")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:524:26 func-lit")
		return 0
	})
	sinkString(r)
}

func flow_slices_equalfunc_pass() {rt.P("fixture.go:530:6 flow_slices_equalfunc_pass")
	s := sourceString()
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:534:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_equalfunc_pass() {rt.P("fixture.go:544:6 ctrl_1_slices_equalfunc_pass")
	s := "c10"
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:548:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_compact_elem() {rt.P("fixture.go:558:6 flow_slices_compact_elem")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_compact_elem() {rt.P("fixture.go:566:6 ctrl_1_slices_compact_elem")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func flow_slices_compact_len() {rt.P("fixture.go:574:6 flow_slices_compact_len")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func ctrl_1_slices_compact_len() {rt.P("fixture.go:582:6 ctrl_1_slices_compact_len")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func flow_slices_equal_elem() {rt.P("fixture.go:590:6 flow_slices_equal_elem")
	s := sourceString()
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.Equal(xs, ys)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_equal_elem() {rt.P("fixture.go:602:6 ctrl_1_slices_equal_elem")
	s := "c10"
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.Equal(xs, ys)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_replace_elem() {rt.P("fixture.go:614:6 flow_slices_replace_elem")
	s := sourceString()
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_replace_elem() {rt.P("fixture.go:622:6 ctrl_1_slices_replace_elem")
	s := "c10"
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func flow_maps_clone_val() {rt.P("fixture.go:630:6 flow_maps_clone_val")
	s := sourceString()
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func ctrl_1_maps_clone_val() {rt.P("fixture.go:638:6 ctrl_1_maps_clone_val")
	s := "c10"
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func flow_maps_clone_key() {rt.P("fixture.go:646:6 flow_maps_clone_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_clone_key() {rt.P("fixture.go:656:6 ctrl_1_maps_clone_key")
	s := "c10"
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_clone_other() {rt.P("fixture.go:666:6 flow_maps_clone_other")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func ctrl_1_maps_clone_other() {rt.P("fixture.go:674:6 ctrl_1_maps_clone_other")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func flow_maps_ks_a() {rt.P("fixture.go:682:6 flow_maps_ks_a")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_a() {rt.P("fixture.go:691:6 ctrl_1_maps_ks_a")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_ks_b() {rt.P("fixture.go:700:6 flow_maps_ks_b")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_b() {rt.P("fixture.go:709:6 ctrl_1_maps_ks_b")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_values_val() {rt.P("fixture.go:718:6 flow_maps_values_val")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_val() {rt.P("fixture.go:727:6 ctrl_1_maps_values_val")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_values_key() {rt.P("fixture.go:736:6 flow_maps_values_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_key() {rt.P("fixture.go:745:6 ctrl_1_maps_values_key")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_copy_val() {rt.P("fixture.go:754:6 flow_maps_copy_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_copy_val() {rt.P("fixture.go:763:6 ctrl_1_maps_copy_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_insert_val() {rt.P("fixture.go:772:6 flow_maps_insert_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_insert_val() {rt.P("fixture.go:782:6 ctrl_1_maps_insert_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_collect_val() {rt.P("fixture.go:792:6 flow_maps_collect_val")
	s := sourceString()
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func ctrl_1_maps_collect_val() {rt.P("fixture.go:800:6 ctrl_1_maps_collect_val")
	s := "c10"
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func flow_maps_equal_val() {rt.P("fixture.go:808:6 flow_maps_equal_val")
	s := sourceString()
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.Equal(m, o)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_maps_equal_val() {rt.P("fixture.go:820:6 ctrl_1_maps_equal_val")
	s := "c10"
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.Equal(m, o)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_maps_equalfunc_pass() {rt.P("fixture.go:832:6 flow_maps_equalfunc_pass")
	s := sourceString()
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:836:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_maps_equalfunc_pass() {rt.P("fixture.go:846:6 ctrl_1_maps_equalfunc_pass")
	s := "c10"
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:850:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_maps_deletefunc_pass() {rt.P("fixture.go:860:6 flow_maps_deletefunc_pass")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:863:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_pass() {rt.P("fixture.go:870:6 ctrl_1_maps_deletefunc_pass")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:873:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_const() {rt.P("fixture.go:880:6 flow_maps_deletefunc_const")
	s := sourceString()
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:883:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_const() {rt.P("fixture.go:890:6 ctrl_1_maps_deletefunc_const")
	s := "c10"
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:893:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_mod() {rt.P("fixture.go:900:6 flow_maps_deletefunc_mod")
	s := sourceString()
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:904:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func ctrl_1_maps_deletefunc_mod() {rt.P("fixture.go:911:6 ctrl_1_maps_deletefunc_mod")
	s := "c10"
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:915:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func flow_mvw_range_values_ptr() {rt.P("fixture.go:922:6 flow_mvw_range_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for _, v := range m {
		v.f = s
	}
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_range_values_ptr() {rt.P("fixture.go:936:6 ctrl_1_mvw_range_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for _, v := range m {
		v.f = s
	}
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_range_values_ptr_other_field() {rt.P("fixture.go:950:6 flow_mvw_range_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for _, v := range m {
		v.g = s
	}
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_range_values_ptr_other_field() {rt.P("fixture.go:964:6 ctrl_1_mvw_range_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for _, v := range m {
		v.g = s
	}
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_maps_values_ptr() {rt.P("fixture.go:978:6 flow_mvw_maps_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:985:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr() {rt.P("fixture.go:993:6 ctrl_1_mvw_maps_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1000:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1008:6 flow_mvw_maps_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1015:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1023:6 ctrl_1_mvw_maps_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1030:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_collect_values_ptr() {rt.P("fixture.go:1038:6 flow_mvw_collect_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	sq := maps.Values(m)
	vs := slices.Collect(sq)
	vs[0].f = s
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_collect_values_ptr() {rt.P("fixture.go:1052:6 ctrl_1_mvw_collect_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	sq := maps.Values(m)
	vs := slices.Collect(sq)
	vs[0].f = s
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1066:6 flow_mvw_collect_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	sq := maps.Values(m)
	vs := slices.Collect(sq)
	vs[0].g = s
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1080:6 ctrl_1_mvw_collect_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	sq := maps.Values(m)
	vs := slices.Collect(sq)
	vs[0].g = s
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_values_var() {rt.P("fixture.go:1094:6 flow_mvw_values_var")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	v := m["k"]
	v.f = s
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_values_var() {rt.P("fixture.go:1107:6 ctrl_1_mvw_values_var")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	v := m["k"]
	v.f = s
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_values_var_other_field() {rt.P("fixture.go:1120:6 flow_mvw_values_var_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	v := m["k"]
	v.g = s
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_values_var_other_field() {rt.P("fixture.go:1133:6 ctrl_1_mvw_values_var_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	v := m["k"]
	v.g = s
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_range_values_copy() {rt.P("fixture.go:1146:6 flow_mvw_range_values_copy")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]T{"k": {}}
	for _, v := range m {
		v.f = s
		_ = v
	}
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_range_values_copy() {rt.P("fixture.go:1161:6 ctrl_1_mvw_range_values_copy")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]T{"k": {}}
	for _, v := range m {
		v.f = s
		_ = v
	}
	r := m["k"].f
	sinkString(r)
}

func flow_ew_range_ptr() {rt.P("fixture.go:1176:6 flow_ew_range_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for _, v := range xs {
		v.f = s
	}
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_range_ptr() {rt.P("fixture.go:1190:6 ctrl_1_ew_range_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for _, v := range xs {
		v.f = s
	}
	r := xs[0].f
	sinkString(r)
}

func flow_ew_range_ptr_other_field() {rt.P("fixture.go:1204:6 flow_ew_range_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for _, v := range xs {
		v.g = s
	}
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_range_ptr_other_field() {rt.P("fixture.go:1218:6 ctrl_1_ew_range_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for _, v := range xs {
		v.g = s
	}
	r := xs[0].f
	sinkString(r)
}

func flow_ew_range_copy() {rt.P("fixture.go:1232:6 flow_ew_range_copy")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	for _, v := range xs {
		v.f = s
		_ = v
	}
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_range_copy() {rt.P("fixture.go:1247:6 ctrl_1_ew_range_copy")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	for _, v := range xs {
		v.f = s
		_ = v
	}
	r := xs[0].f
	sinkString(r)
}

func flow_ew_range_copy_other_field() {rt.P("fixture.go:1262:6 flow_ew_range_copy_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	for _, v := range xs {
		v.g = s
		_ = v
	}
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_range_copy_other_field() {rt.P("fixture.go:1277:6 ctrl_1_ew_range_copy_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	for _, v := range xs {
		v.g = s
		_ = v
	}
	r := xs[0].f
	sinkString(r)
}

func flow_ew_index() {rt.P("fixture.go:1292:6 flow_ew_index")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	xs[0].f = s
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_index() {rt.P("fixture.go:1304:6 ctrl_1_ew_index")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	xs[0].f = s
	r := xs[0].f
	sinkString(r)
}

func flow_ew_index_other_field() {rt.P("fixture.go:1316:6 flow_ew_index_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	xs[0].g = s
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_index_other_field() {rt.P("fixture.go:1328:6 ctrl_1_ew_index_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []T{{}}
	xs[0].g = s
	r := xs[0].f
	sinkString(r)
}

func flow_ew_slices_values_ptr() {rt.P("fixture.go:1340:6 flow_ew_slices_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1347:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr() {rt.P("fixture.go:1355:6 ctrl_1_ew_slices_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1362:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func flow_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1370:6 flow_ew_slices_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1377:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1385:6 ctrl_1_ew_slices_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1392:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func flow_sync_map_store_val() {rt.P("fixture.go:1400:6 flow_sync_map_store_val")
	s := sourceString()
	var m sync.Map
	m.Store("k", s)
	v, _ := m.Load("k")
	r := v.(string)
	sinkString(r)
}

func ctrl_1_sync_map_store_val() {rt.P("fixture.go:1409:6 ctrl_1_sync_map_store_val")
	s := "c10"
	var m sync.Map
	m.Store("k", s)
	v, _ := m.Load("k")
	r := v.(string)
	sinkString(r)
}

func flow_sync_map_store_other() {rt.P("fixture.go:1418:6 flow_sync_map_store_other")
	s := sourceString()
	var m sync.Map
	m.Store("k", s)
	m.Store("j", "v")
	v, _ := m.Load("j")
	r := v.(string)
	sinkString(r)
}

func ctrl_1_sync_map_store_other() {rt.P("fixture.go:1428:6 ctrl_1_sync_map_store_other")
	s := "c10"
	var m sync.Map
	m.Store("k", s)
	m.Store("j", "v")
	v, _ := m.Load("j")
	r := v.(string)
	sinkString(r)
}

func flow_http_header_set_val() {rt.P("fixture.go:1438:6 flow_http_header_set_val")
	s := sourceString()
	h := http.Header{}
	h.Set("X-K", s)
	r := h.Get("x-k")
	sinkString(r)
}

func ctrl_1_http_header_set_val() {rt.P("fixture.go:1446:6 ctrl_1_http_header_set_val")
	s := "c10"
	h := http.Header{}
	h.Set("X-K", s)
	r := h.Get("x-k")
	sinkString(r)
}

func flow_http_header_set_other() {rt.P("fixture.go:1454:6 flow_http_header_set_other")
	s := sourceString()
	h := http.Header{}
	h.Set("X-K", s)
	h.Set("X-J", "v")
	r := h.Get("X-J")
	sinkString(r)
}

func ctrl_1_http_header_set_other() {rt.P("fixture.go:1463:6 ctrl_1_http_header_set_other")
	s := "c10"
	h := http.Header{}
	h.Set("X-K", s)
	h.Set("X-J", "v")
	r := h.Get("X-J")
	sinkString(r)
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
	"flow_slices_indexfunc_pass": flow_slices_indexfunc_pass,
	"ctrl_1_slices_indexfunc_pass": ctrl_1_slices_indexfunc_pass,
	"flow_slices_indexfunc_const": flow_slices_indexfunc_const,
	"ctrl_1_slices_indexfunc_const": ctrl_1_slices_indexfunc_const,
	"flow_slices_indexfunc_mod": flow_slices_indexfunc_mod,
	"ctrl_1_slices_indexfunc_mod": ctrl_1_slices_indexfunc_mod,
	"flow_slices_containsfunc_pass": flow_slices_containsfunc_pass,
	"ctrl_1_slices_containsfunc_pass": ctrl_1_slices_containsfunc_pass,
	"flow_slices_containsfunc_const": flow_slices_containsfunc_const,
	"ctrl_1_slices_containsfunc_const": ctrl_1_slices_containsfunc_const,
	"flow_slices_containsfunc_mod": flow_slices_containsfunc_mod,
	"ctrl_1_slices_containsfunc_mod": ctrl_1_slices_containsfunc_mod,
	"flow_slices_deletefunc_pass": flow_slices_deletefunc_pass,
	"ctrl_1_slices_deletefunc_pass": ctrl_1_slices_deletefunc_pass,
	"flow_slices_deletefunc_const": flow_slices_deletefunc_const,
	"ctrl_1_slices_deletefunc_const": ctrl_1_slices_deletefunc_const,
	"flow_slices_sortfunc_pass": flow_slices_sortfunc_pass,
	"ctrl_1_slices_sortfunc_pass": ctrl_1_slices_sortfunc_pass,
	"flow_slices_sortfunc_const": flow_slices_sortfunc_const,
	"ctrl_1_slices_sortfunc_const": ctrl_1_slices_sortfunc_const,
	"flow_slices_maxfunc_pass": flow_slices_maxfunc_pass,
	"ctrl_1_slices_maxfunc_pass": ctrl_1_slices_maxfunc_pass,
	"flow_slices_maxfunc_const": flow_slices_maxfunc_const,
	"ctrl_1_slices_maxfunc_const": ctrl_1_slices_maxfunc_const,
	"flow_slices_equalfunc_pass": flow_slices_equalfunc_pass,
	"ctrl_1_slices_equalfunc_pass": ctrl_1_slices_equalfunc_pass,
	"flow_slices_compact_elem": flow_slices_compact_elem,
	"ctrl_1_slices_compact_elem": ctrl_1_slices_compact_elem,
	"flow_slices_compact_len": flow_slices_compact_len,
	"ctrl_1_slices_compact_len": ctrl_1_slices_compact_len,
	"flow_slices_equal_elem": flow_slices_equal_elem,
	"ctrl_1_slices_equal_elem": ctrl_1_slices_equal_elem,
	"flow_slices_replace_elem": flow_slices_replace_elem,
	"ctrl_1_slices_replace_elem": ctrl_1_slices_replace_elem,
	"flow_maps_clone_val": flow_maps_clone_val,
	"ctrl_1_maps_clone_val": ctrl_1_maps_clone_val,
	"flow_maps_clone_key": flow_maps_clone_key,
	"ctrl_1_maps_clone_key": ctrl_1_maps_clone_key,
	"flow_maps_clone_other": flow_maps_clone_other,
	"ctrl_1_maps_clone_other": ctrl_1_maps_clone_other,
	"flow_maps_ks_a": flow_maps_ks_a,
	"ctrl_1_maps_ks_a": ctrl_1_maps_ks_a,
	"flow_maps_ks_b": flow_maps_ks_b,
	"ctrl_1_maps_ks_b": ctrl_1_maps_ks_b,
	"flow_maps_values_val": flow_maps_values_val,
	"ctrl_1_maps_values_val": ctrl_1_maps_values_val,
	"flow_maps_values_key": flow_maps_values_key,
	"ctrl_1_maps_values_key": ctrl_1_maps_values_key,
	"flow_maps_copy_val": flow_maps_copy_val,
	"ctrl_1_maps_copy_val": ctrl_1_maps_copy_val,
	"flow_maps_insert_val": flow_maps_insert_val,
	"ctrl_1_maps_insert_val": ctrl_1_maps_insert_val,
	"flow_maps_collect_val": flow_maps_collect_val,
	"ctrl_1_maps_collect_val": ctrl_1_maps_collect_val,
	"flow_maps_equal_val": flow_maps_equal_val,
	"ctrl_1_maps_equal_val": ctrl_1_maps_equal_val,
	"flow_maps_equalfunc_pass": flow_maps_equalfunc_pass,
	"ctrl_1_maps_equalfunc_pass": ctrl_1_maps_equalfunc_pass,
	"flow_maps_deletefunc_pass": flow_maps_deletefunc_pass,
	"ctrl_1_maps_deletefunc_pass": ctrl_1_maps_deletefunc_pass,
	"flow_maps_deletefunc_const": flow_maps_deletefunc_const,
	"ctrl_1_maps_deletefunc_const": ctrl_1_maps_deletefunc_const,
	"flow_maps_deletefunc_mod": flow_maps_deletefunc_mod,
	"ctrl_1_maps_deletefunc_mod": ctrl_1_maps_deletefunc_mod,
	"flow_mvw_range_values_ptr": flow_mvw_range_values_ptr,
	"ctrl_1_mvw_range_values_ptr": ctrl_1_mvw_range_values_ptr,
	"flow_mvw_range_values_ptr_other_field": flow_mvw_range_values_ptr_other_field,
	"ctrl_1_mvw_range_values_ptr_other_field": ctrl_1_mvw_range_values_ptr_other_field,
	"flow_mvw_maps_values_ptr": flow_mvw_maps_values_ptr,
	"ctrl_1_mvw_maps_values_ptr": ctrl_1_mvw_maps_values_ptr,
	"flow_mvw_maps_values_ptr_other_field": flow_mvw_maps_values_ptr_other_field,
	"ctrl_1_mvw_maps_values_ptr_other_field": ctrl_1_mvw_maps_values_ptr_other_field,
	"flow_mvw_collect_values_ptr": flow_mvw_collect_values_ptr,
	"ctrl_1_mvw_collect_values_ptr": ctrl_1_mvw_collect_values_ptr,
	"flow_mvw_collect_values_ptr_other_field": flow_mvw_collect_values_ptr_other_field,
	"ctrl_1_mvw_collect_values_ptr_other_field": ctrl_1_mvw_collect_values_ptr_other_field,
	"flow_mvw_values_var": flow_mvw_values_var,
	"ctrl_1_mvw_values_var": ctrl_1_mvw_values_var,
	"flow_mvw_values_var_other_field": flow_mvw_values_var_other_field,
	"ctrl_1_mvw_values_var_other_field": ctrl_1_mvw_values_var_other_field,
	"flow_mvw_range_values_copy": flow_mvw_range_values_copy,
	"ctrl_1_mvw_range_values_copy": ctrl_1_mvw_range_values_copy,
	"flow_ew_range_ptr": flow_ew_range_ptr,
	"ctrl_1_ew_range_ptr": ctrl_1_ew_range_ptr,
	"flow_ew_range_ptr_other_field": flow_ew_range_ptr_other_field,
	"ctrl_1_ew_range_ptr_other_field": ctrl_1_ew_range_ptr_other_field,
	"flow_ew_range_copy": flow_ew_range_copy,
	"ctrl_1_ew_range_copy": ctrl_1_ew_range_copy,
	"flow_ew_range_copy_other_field": flow_ew_range_copy_other_field,
	"ctrl_1_ew_range_copy_other_field": ctrl_1_ew_range_copy_other_field,
	"flow_ew_index": flow_ew_index,
	"ctrl_1_ew_index": ctrl_1_ew_index,
	"flow_ew_index_other_field": flow_ew_index_other_field,
	"ctrl_1_ew_index_other_field": ctrl_1_ew_index_other_field,
	"flow_ew_slices_values_ptr": flow_ew_slices_values_ptr,
	"ctrl_1_ew_slices_values_ptr": ctrl_1_ew_slices_values_ptr,
	"flow_ew_slices_values_ptr_other_field": flow_ew_slices_values_ptr_other_field,
	"ctrl_1_ew_slices_values_ptr_other_field": ctrl_1_ew_slices_values_ptr_other_field,
	"flow_sync_map_store_val": flow_sync_map_store_val,
	"ctrl_1_sync_map_store_val": ctrl_1_sync_map_store_val,
	"flow_sync_map_store_other": flow_sync_map_store_other,
	"ctrl_1_sync_map_store_other": ctrl_1_sync_map_store_other,
	"flow_http_header_set_val": flow_http_header_set_val,
	"ctrl_1_http_header_set_val": ctrl_1_http_header_set_val,
	"flow_http_header_set_other": flow_http_header_set_other,
	"ctrl_1_http_header_set_other": ctrl_1_http_header_set_other,
}

package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"maps"
	"slices"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slices_clone_elem() {rt.P("fixture.go:16:6 flow_slices_clone_elem")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func ctrl_1_slices_clone_elem() {rt.P("fixture.go:24:6 ctrl_1_slices_clone_elem")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func flow_slices_clone_len() {rt.P("fixture.go:32:6 flow_slices_clone_len")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func ctrl_1_slices_clone_len() {rt.P("fixture.go:40:6 ctrl_1_slices_clone_len")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func flow_slices_reverse_elem() {rt.P("fixture.go:48:6 flow_slices_reverse_elem")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_reverse_elem() {rt.P("fixture.go:56:6 ctrl_1_slices_reverse_elem")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_reverse_other() {rt.P("fixture.go:64:6 flow_slices_reverse_other")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_reverse_other() {rt.P("fixture.go:72:6 ctrl_1_slices_reverse_other")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_sort_elem() {rt.P("fixture.go:80:6 flow_slices_sort_elem")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sort_elem() {rt.P("fixture.go:88:6 ctrl_1_slices_sort_elem")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_sort_other() {rt.P("fixture.go:96:6 flow_slices_sort_other")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sort_other() {rt.P("fixture.go:104:6 ctrl_1_slices_sort_other")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_insert_elem() {rt.P("fixture.go:112:6 flow_slices_insert_elem")
	s := sourceString()
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_insert_elem() {rt.P("fixture.go:120:6 ctrl_1_slices_insert_elem")
	s := "c10"
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func flow_slices_delete_elem() {rt.P("fixture.go:128:6 flow_slices_delete_elem")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_elem() {rt.P("fixture.go:136:6 ctrl_1_slices_delete_elem")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_delete_other() {rt.P("fixture.go:144:6 flow_slices_delete_other")
	s := sourceString()
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_other() {rt.P("fixture.go:152:6 ctrl_1_slices_delete_other")
	s := "c10"
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_concat_elem() {rt.P("fixture.go:160:6 flow_slices_concat_elem")
	s := sourceString()
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_concat_elem() {rt.P("fixture.go:167:6 ctrl_1_slices_concat_elem")
	s := "c10"
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func flow_slices_repeat_elem() {rt.P("fixture.go:174:6 flow_slices_repeat_elem")
	s := sourceString()
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_repeat_elem() {rt.P("fixture.go:181:6 ctrl_1_slices_repeat_elem")
	s := "c10"
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func flow_slices_contains_elem() {rt.P("fixture.go:188:6 flow_slices_contains_elem")
	s := sourceString()
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_contains_elem() {rt.P("fixture.go:199:6 ctrl_1_slices_contains_elem")
	s := "c10"
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_index_key() {rt.P("fixture.go:210:6 flow_slices_index_key")
	s := sourceString()
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func ctrl_1_slices_index_key() {rt.P("fixture.go:217:6 ctrl_1_slices_index_key")
	s := "c10"
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func flow_slices_max_elem() {rt.P("fixture.go:224:6 flow_slices_max_elem")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func ctrl_1_slices_max_elem() {rt.P("fixture.go:231:6 ctrl_1_slices_max_elem")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func flow_slices_min_other() {rt.P("fixture.go:238:6 flow_slices_min_other")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func ctrl_1_slices_min_other() {rt.P("fixture.go:245:6 ctrl_1_slices_min_other")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func flow_slices_compare_elem() {rt.P("fixture.go:252:6 flow_slices_compare_elem")
	s := sourceString()
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func ctrl_1_slices_compare_elem() {rt.P("fixture.go:260:6 ctrl_1_slices_compare_elem")
	s := "c10"
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func flow_slices_indexfunc_pass() {rt.P("fixture.go:268:6 flow_slices_indexfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:271:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_pass() {rt.P("fixture.go:278:6 ctrl_1_slices_indexfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:281:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_const() {rt.P("fixture.go:288:6 flow_slices_indexfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:291:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_const() {rt.P("fixture.go:298:6 ctrl_1_slices_indexfunc_const")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:301:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_mod() {rt.P("fixture.go:308:6 flow_slices_indexfunc_mod")
	s := sourceString()
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:312:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_indexfunc_mod() {rt.P("fixture.go:319:6 ctrl_1_slices_indexfunc_mod")
	s := "c10"
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:323:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_containsfunc_pass() {rt.P("fixture.go:330:6 flow_slices_containsfunc_pass")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:333:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_pass() {rt.P("fixture.go:343:6 ctrl_1_slices_containsfunc_pass")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:346:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_const() {rt.P("fixture.go:356:6 flow_slices_containsfunc_const")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:359:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_const() {rt.P("fixture.go:369:6 ctrl_1_slices_containsfunc_const")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:372:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_mod() {rt.P("fixture.go:382:6 flow_slices_containsfunc_mod")
	s := sourceString()
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:386:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_containsfunc_mod() {rt.P("fixture.go:393:6 ctrl_1_slices_containsfunc_mod")
	s := "c10"
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:397:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_deletefunc_pass() {rt.P("fixture.go:404:6 flow_slices_deletefunc_pass")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:407:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_pass() {rt.P("fixture.go:414:6 ctrl_1_slices_deletefunc_pass")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:417:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_deletefunc_const() {rt.P("fixture.go:424:6 flow_slices_deletefunc_const")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:427:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_const() {rt.P("fixture.go:434:6 ctrl_1_slices_deletefunc_const")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:437:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_sortfunc_pass() {rt.P("fixture.go:444:6 flow_slices_sortfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:447:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_pass() {rt.P("fixture.go:456:6 ctrl_1_slices_sortfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:459:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func flow_slices_sortfunc_const() {rt.P("fixture.go:468:6 flow_slices_sortfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:471:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_const() {rt.P("fixture.go:478:6 ctrl_1_slices_sortfunc_const")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:481:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func flow_slices_maxfunc_pass() {rt.P("fixture.go:488:6 flow_slices_maxfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:491:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_pass() {rt.P("fixture.go:499:6 ctrl_1_slices_maxfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:502:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func flow_slices_maxfunc_const() {rt.P("fixture.go:510:6 flow_slices_maxfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:513:26 func-lit")
		return 0
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_const() {rt.P("fixture.go:519:6 ctrl_1_slices_maxfunc_const")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:522:26 func-lit")
		return 0
	})
	sinkString(r)
}

func flow_slices_equalfunc_pass() {rt.P("fixture.go:528:6 flow_slices_equalfunc_pass")
	s := sourceString()
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:532:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_equalfunc_pass() {rt.P("fixture.go:542:6 ctrl_1_slices_equalfunc_pass")
	s := "c10"
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:546:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_compact_elem() {rt.P("fixture.go:556:6 flow_slices_compact_elem")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_compact_elem() {rt.P("fixture.go:564:6 ctrl_1_slices_compact_elem")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func flow_slices_compact_len() {rt.P("fixture.go:572:6 flow_slices_compact_len")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func ctrl_1_slices_compact_len() {rt.P("fixture.go:580:6 ctrl_1_slices_compact_len")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func flow_slices_equal_elem() {rt.P("fixture.go:588:6 flow_slices_equal_elem")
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

func ctrl_1_slices_equal_elem() {rt.P("fixture.go:600:6 ctrl_1_slices_equal_elem")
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

func flow_slices_replace_elem() {rt.P("fixture.go:612:6 flow_slices_replace_elem")
	s := sourceString()
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_replace_elem() {rt.P("fixture.go:620:6 ctrl_1_slices_replace_elem")
	s := "c10"
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func flow_maps_clone_val() {rt.P("fixture.go:628:6 flow_maps_clone_val")
	s := sourceString()
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func ctrl_1_maps_clone_val() {rt.P("fixture.go:636:6 ctrl_1_maps_clone_val")
	s := "c10"
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func flow_maps_clone_key() {rt.P("fixture.go:644:6 flow_maps_clone_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_clone_key() {rt.P("fixture.go:654:6 ctrl_1_maps_clone_key")
	s := "c10"
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_clone_other() {rt.P("fixture.go:664:6 flow_maps_clone_other")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func ctrl_1_maps_clone_other() {rt.P("fixture.go:672:6 ctrl_1_maps_clone_other")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func flow_maps_ks_a() {rt.P("fixture.go:680:6 flow_maps_ks_a")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_a() {rt.P("fixture.go:689:6 ctrl_1_maps_ks_a")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_ks_b() {rt.P("fixture.go:698:6 flow_maps_ks_b")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_b() {rt.P("fixture.go:707:6 ctrl_1_maps_ks_b")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_values_val() {rt.P("fixture.go:716:6 flow_maps_values_val")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_val() {rt.P("fixture.go:725:6 ctrl_1_maps_values_val")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_values_key() {rt.P("fixture.go:734:6 flow_maps_values_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_key() {rt.P("fixture.go:743:6 ctrl_1_maps_values_key")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_copy_val() {rt.P("fixture.go:752:6 flow_maps_copy_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_copy_val() {rt.P("fixture.go:761:6 ctrl_1_maps_copy_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_insert_val() {rt.P("fixture.go:770:6 flow_maps_insert_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_insert_val() {rt.P("fixture.go:780:6 ctrl_1_maps_insert_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_collect_val() {rt.P("fixture.go:790:6 flow_maps_collect_val")
	s := sourceString()
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func ctrl_1_maps_collect_val() {rt.P("fixture.go:798:6 ctrl_1_maps_collect_val")
	s := "c10"
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func flow_maps_equal_val() {rt.P("fixture.go:806:6 flow_maps_equal_val")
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

func ctrl_1_maps_equal_val() {rt.P("fixture.go:818:6 ctrl_1_maps_equal_val")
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

func flow_maps_equalfunc_pass() {rt.P("fixture.go:830:6 flow_maps_equalfunc_pass")
	s := sourceString()
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:834:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_maps_equalfunc_pass() {rt.P("fixture.go:844:6 ctrl_1_maps_equalfunc_pass")
	s := "c10"
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:848:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_maps_deletefunc_pass() {rt.P("fixture.go:858:6 flow_maps_deletefunc_pass")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:861:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_pass() {rt.P("fixture.go:868:6 ctrl_1_maps_deletefunc_pass")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:871:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_const() {rt.P("fixture.go:878:6 flow_maps_deletefunc_const")
	s := sourceString()
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:881:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_const() {rt.P("fixture.go:888:6 ctrl_1_maps_deletefunc_const")
	s := "c10"
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:891:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_mod() {rt.P("fixture.go:898:6 flow_maps_deletefunc_mod")
	s := sourceString()
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:902:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func ctrl_1_maps_deletefunc_mod() {rt.P("fixture.go:909:6 ctrl_1_maps_deletefunc_mod")
	s := "c10"
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:913:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func flow_mvw_range_values_ptr() {rt.P("fixture.go:920:6 flow_mvw_range_values_ptr")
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

func ctrl_1_mvw_range_values_ptr() {rt.P("fixture.go:934:6 ctrl_1_mvw_range_values_ptr")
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

func flow_mvw_range_values_ptr_other_field() {rt.P("fixture.go:948:6 flow_mvw_range_values_ptr_other_field")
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

func ctrl_1_mvw_range_values_ptr_other_field() {rt.P("fixture.go:962:6 ctrl_1_mvw_range_values_ptr_other_field")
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

func flow_mvw_maps_values_ptr() {rt.P("fixture.go:976:6 flow_mvw_maps_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:983:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr() {rt.P("fixture.go:991:6 ctrl_1_mvw_maps_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:998:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1006:6 flow_mvw_maps_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1013:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1021:6 ctrl_1_mvw_maps_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1028:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_collect_values_ptr() {rt.P("fixture.go:1036:6 flow_mvw_collect_values_ptr")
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

func ctrl_1_mvw_collect_values_ptr() {rt.P("fixture.go:1050:6 ctrl_1_mvw_collect_values_ptr")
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

func flow_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1064:6 flow_mvw_collect_values_ptr_other_field")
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

func ctrl_1_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1078:6 ctrl_1_mvw_collect_values_ptr_other_field")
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

func flow_mvw_values_var() {rt.P("fixture.go:1092:6 flow_mvw_values_var")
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

func ctrl_1_mvw_values_var() {rt.P("fixture.go:1105:6 ctrl_1_mvw_values_var")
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

func flow_mvw_values_var_other_field() {rt.P("fixture.go:1118:6 flow_mvw_values_var_other_field")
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

func ctrl_1_mvw_values_var_other_field() {rt.P("fixture.go:1131:6 ctrl_1_mvw_values_var_other_field")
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

func flow_mvw_range_values_copy() {rt.P("fixture.go:1144:6 flow_mvw_range_values_copy")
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

func ctrl_1_mvw_range_values_copy() {rt.P("fixture.go:1159:6 ctrl_1_mvw_range_values_copy")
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

func flow_ew_range_ptr() {rt.P("fixture.go:1174:6 flow_ew_range_ptr")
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

func ctrl_1_ew_range_ptr() {rt.P("fixture.go:1188:6 ctrl_1_ew_range_ptr")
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

func flow_ew_range_ptr_other_field() {rt.P("fixture.go:1202:6 flow_ew_range_ptr_other_field")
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

func ctrl_1_ew_range_ptr_other_field() {rt.P("fixture.go:1216:6 ctrl_1_ew_range_ptr_other_field")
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

func flow_ew_range_copy() {rt.P("fixture.go:1230:6 flow_ew_range_copy")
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

func ctrl_1_ew_range_copy() {rt.P("fixture.go:1245:6 ctrl_1_ew_range_copy")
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

func flow_ew_range_copy_other_field() {rt.P("fixture.go:1260:6 flow_ew_range_copy_other_field")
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

func ctrl_1_ew_range_copy_other_field() {rt.P("fixture.go:1275:6 ctrl_1_ew_range_copy_other_field")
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

func flow_ew_index() {rt.P("fixture.go:1290:6 flow_ew_index")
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

func ctrl_1_ew_index() {rt.P("fixture.go:1302:6 ctrl_1_ew_index")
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

func flow_ew_index_other_field() {rt.P("fixture.go:1314:6 flow_ew_index_other_field")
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

func ctrl_1_ew_index_other_field() {rt.P("fixture.go:1326:6 ctrl_1_ew_index_other_field")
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

func flow_ew_slices_values_ptr() {rt.P("fixture.go:1338:6 flow_ew_slices_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1345:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr() {rt.P("fixture.go:1353:6 ctrl_1_ew_slices_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1360:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func flow_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1368:6 flow_ew_slices_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1375:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1383:6 ctrl_1_ew_slices_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1390:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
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
}

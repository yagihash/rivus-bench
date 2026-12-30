package main

import (
	"container/list"
	"container/ring"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"maps"
	"net/http"
	"slices"
	"sync"
)

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slices_clone_elem() {rt.P("fixture.go:20:6 flow_slices_clone_elem")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func ctrl_1_slices_clone_elem() {rt.P("fixture.go:28:6 ctrl_1_slices_clone_elem")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	r := c[0]
	sinkString(r)
}

func flow_slices_clone_len() {rt.P("fixture.go:36:6 flow_slices_clone_len")
	s := sourceString()
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func ctrl_1_slices_clone_len() {rt.P("fixture.go:44:6 ctrl_1_slices_clone_len")
	s := "c10"
	xs := []string{s}
	c := slices.Clone(xs)
	n := len(c[0])
	sink(n)
}

func flow_slices_reverse_elem() {rt.P("fixture.go:52:6 flow_slices_reverse_elem")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_reverse_elem() {rt.P("fixture.go:60:6 ctrl_1_slices_reverse_elem")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_reverse_other() {rt.P("fixture.go:68:6 flow_slices_reverse_other")
	s := sourceString()
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_reverse_other() {rt.P("fixture.go:76:6 ctrl_1_slices_reverse_other")
	s := "c10"
	xs := []string{s, "k"}
	slices.Reverse(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_sort_elem() {rt.P("fixture.go:84:6 flow_slices_sort_elem")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sort_elem() {rt.P("fixture.go:92:6 ctrl_1_slices_sort_elem")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[1]
	sinkString(r)
}

func flow_slices_sort_other() {rt.P("fixture.go:100:6 flow_slices_sort_other")
	s := sourceString()
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sort_other() {rt.P("fixture.go:108:6 ctrl_1_slices_sort_other")
	s := "c10"
	xs := []string{s, "a"}
	slices.Sort(xs)
	r := xs[0]
	sinkString(r)
}

func flow_slices_insert_elem() {rt.P("fixture.go:116:6 flow_slices_insert_elem")
	s := sourceString()
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_insert_elem() {rt.P("fixture.go:124:6 ctrl_1_slices_insert_elem")
	s := "c10"
	xs := []string{"a"}
	ys := slices.Insert(xs, 1, s)
	r := ys[1]
	sinkString(r)
}

func flow_slices_delete_elem() {rt.P("fixture.go:132:6 flow_slices_delete_elem")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_elem() {rt.P("fixture.go:140:6 ctrl_1_slices_delete_elem")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_delete_other() {rt.P("fixture.go:148:6 flow_slices_delete_other")
	s := sourceString()
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_delete_other() {rt.P("fixture.go:156:6 ctrl_1_slices_delete_other")
	s := "c10"
	xs := []string{s, "k"}
	ys := slices.Delete(xs, 1, 2)
	r := ys[0]
	sinkString(r)
}

func flow_slices_concat_elem() {rt.P("fixture.go:164:6 flow_slices_concat_elem")
	s := sourceString()
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_concat_elem() {rt.P("fixture.go:171:6 ctrl_1_slices_concat_elem")
	s := "c10"
	ys := slices.Concat([]string{"a"}, []string{s})
	r := ys[1]
	sinkString(r)
}

func flow_slices_repeat_elem() {rt.P("fixture.go:178:6 flow_slices_repeat_elem")
	s := sourceString()
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func ctrl_1_slices_repeat_elem() {rt.P("fixture.go:185:6 ctrl_1_slices_repeat_elem")
	s := "c10"
	ys := slices.Repeat([]string{s}, 2)
	r := ys[1]
	sinkString(r)
}

func flow_slices_contains_elem() {rt.P("fixture.go:192:6 flow_slices_contains_elem")
	s := sourceString()
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_contains_elem() {rt.P("fixture.go:203:6 ctrl_1_slices_contains_elem")
	s := "c10"
	xs := []string{s}
	ok := slices.Contains(xs, "k")
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_index_key() {rt.P("fixture.go:214:6 flow_slices_index_key")
	s := sourceString()
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func ctrl_1_slices_index_key() {rt.P("fixture.go:221:6 ctrl_1_slices_index_key")
	s := "c10"
	xs := []string{"a", s}
	n := slices.Index(xs, s)
	sink(n)
}

func flow_slices_max_elem() {rt.P("fixture.go:228:6 flow_slices_max_elem")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func ctrl_1_slices_max_elem() {rt.P("fixture.go:235:6 ctrl_1_slices_max_elem")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Max(xs)
	sinkString(r)
}

func flow_slices_min_other() {rt.P("fixture.go:242:6 flow_slices_min_other")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func ctrl_1_slices_min_other() {rt.P("fixture.go:249:6 ctrl_1_slices_min_other")
	s := "c10"
	xs := []string{"a", s}
	r := slices.Min(xs)
	sinkString(r)
}

func flow_slices_compare_elem() {rt.P("fixture.go:256:6 flow_slices_compare_elem")
	s := sourceString()
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func ctrl_1_slices_compare_elem() {rt.P("fixture.go:264:6 ctrl_1_slices_compare_elem")
	s := "c10"
	xs := []string{s}
	ys := []string{"src5"}
	n := slices.Compare(xs, ys)
	sink(n)
}

func flow_slices_indexfunc_pass() {rt.P("fixture.go:272:6 flow_slices_indexfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:275:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_pass() {rt.P("fixture.go:282:6 ctrl_1_slices_indexfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:285:28 func-lit")
		return e != "a"
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_const() {rt.P("fixture.go:292:6 flow_slices_indexfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:295:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func ctrl_1_slices_indexfunc_const() {rt.P("fixture.go:302:6 ctrl_1_slices_indexfunc_const")
	s := "c10"
	xs := []string{"a", s}
	i := slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:305:28 func-lit")
		return true
	})
	r := xs[i]
	sinkString(r)
}

func flow_slices_indexfunc_mod() {rt.P("fixture.go:312:6 flow_slices_indexfunc_mod")
	s := sourceString()
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:316:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_indexfunc_mod() {rt.P("fixture.go:323:6 ctrl_1_slices_indexfunc_mod")
	s := "c10"
	xs := []string{"a", s}
	got := ""
	_ = slices.IndexFunc(xs, func(e string) bool {rt.P("fixture.go:327:27 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_containsfunc_pass() {rt.P("fixture.go:334:6 flow_slices_containsfunc_pass")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:337:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_pass() {rt.P("fixture.go:347:6 ctrl_1_slices_containsfunc_pass")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:350:32 func-lit")
		return len(e) > 4
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_const() {rt.P("fixture.go:360:6 flow_slices_containsfunc_const")
	s := sourceString()
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:363:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_containsfunc_const() {rt.P("fixture.go:373:6 ctrl_1_slices_containsfunc_const")
	s := "c10"
	xs := []string{s}
	ok := slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:376:32 func-lit")
		return true
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_containsfunc_mod() {rt.P("fixture.go:386:6 flow_slices_containsfunc_mod")
	s := sourceString()
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:390:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func ctrl_1_slices_containsfunc_mod() {rt.P("fixture.go:397:6 ctrl_1_slices_containsfunc_mod")
	s := "c10"
	xs := []string{s}
	got := ""
	_ = slices.ContainsFunc(xs, func(e string) bool {rt.P("fixture.go:401:30 func-lit")
		got = e
		return false
	})
	sinkString(got)
}

func flow_slices_deletefunc_pass() {rt.P("fixture.go:408:6 flow_slices_deletefunc_pass")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:411:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_pass() {rt.P("fixture.go:418:6 ctrl_1_slices_deletefunc_pass")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:421:30 func-lit")
		return e == "k"
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_deletefunc_const() {rt.P("fixture.go:428:6 flow_slices_deletefunc_const")
	s := sourceString()
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:431:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_deletefunc_const() {rt.P("fixture.go:438:6 ctrl_1_slices_deletefunc_const")
	s := "c10"
	xs := []string{"k", s}
	ys := slices.DeleteFunc(xs, func(e string) bool {rt.P("fixture.go:441:30 func-lit")
		return false
	})
	r := ys[0]
	sinkString(r)
}

func flow_slices_sortfunc_pass() {rt.P("fixture.go:448:6 flow_slices_sortfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:451:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_pass() {rt.P("fixture.go:460:6 ctrl_1_slices_sortfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:463:22 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	r := xs[1]
	sinkString(r)
}

func flow_slices_sortfunc_const() {rt.P("fixture.go:472:6 flow_slices_sortfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:475:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func ctrl_1_slices_sortfunc_const() {rt.P("fixture.go:482:6 ctrl_1_slices_sortfunc_const")
	s := "c10"
	xs := []string{"a", s}
	slices.SortFunc(xs, func(a, b string) int {rt.P("fixture.go:485:22 func-lit")
		return 0
	})
	r := xs[0]
	sinkString(r)
}

func flow_slices_maxfunc_pass() {rt.P("fixture.go:492:6 flow_slices_maxfunc_pass")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:495:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_pass() {rt.P("fixture.go:503:6 ctrl_1_slices_maxfunc_pass")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:506:26 func-lit")
		x := len(a)
		y := len(b)
		return x - y
	})
	sinkString(r)
}

func flow_slices_maxfunc_const() {rt.P("fixture.go:514:6 flow_slices_maxfunc_const")
	s := sourceString()
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:517:26 func-lit")
		return 0
	})
	sinkString(r)
}

func ctrl_1_slices_maxfunc_const() {rt.P("fixture.go:523:6 ctrl_1_slices_maxfunc_const")
	s := "c10"
	xs := []string{"a", s}
	r := slices.MaxFunc(xs, func(a, b string) int {rt.P("fixture.go:526:26 func-lit")
		return 0
	})
	sinkString(r)
}

func flow_slices_equalfunc_pass() {rt.P("fixture.go:532:6 flow_slices_equalfunc_pass")
	s := sourceString()
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:536:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_slices_equalfunc_pass() {rt.P("fixture.go:546:6 ctrl_1_slices_equalfunc_pass")
	s := "c10"
	xs := []string{s}
	ys := []string{"k"}
	ok := slices.EqualFunc(xs, ys, func(a, b string) bool {rt.P("fixture.go:550:33 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_slices_compact_elem() {rt.P("fixture.go:560:6 flow_slices_compact_elem")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_compact_elem() {rt.P("fixture.go:568:6 ctrl_1_slices_compact_elem")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	r := ys[0]
	sinkString(r)
}

func flow_slices_compact_len() {rt.P("fixture.go:576:6 flow_slices_compact_len")
	s := sourceString()
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func ctrl_1_slices_compact_len() {rt.P("fixture.go:584:6 ctrl_1_slices_compact_len")
	s := "c10"
	xs := []string{s, s}
	ys := slices.Compact(xs)
	n := len(ys)
	sink(n)
}

func flow_slices_equal_elem() {rt.P("fixture.go:592:6 flow_slices_equal_elem")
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

func ctrl_1_slices_equal_elem() {rt.P("fixture.go:604:6 ctrl_1_slices_equal_elem")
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

func flow_slices_replace_elem() {rt.P("fixture.go:616:6 flow_slices_replace_elem")
	s := sourceString()
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func ctrl_1_slices_replace_elem() {rt.P("fixture.go:624:6 ctrl_1_slices_replace_elem")
	s := "c10"
	xs := []string{"a", "b"}
	ys := slices.Replace(xs, 0, 1, s)
	r := ys[0]
	sinkString(r)
}

func flow_maps_clone_val() {rt.P("fixture.go:632:6 flow_maps_clone_val")
	s := sourceString()
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func ctrl_1_maps_clone_val() {rt.P("fixture.go:640:6 ctrl_1_maps_clone_val")
	s := "c10"
	m := map[string]string{"k": s}
	c := maps.Clone(m)
	r := c["k"]
	sinkString(r)
}

func flow_maps_clone_key() {rt.P("fixture.go:648:6 flow_maps_clone_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_clone_key() {rt.P("fixture.go:658:6 ctrl_1_maps_clone_key")
	s := "c10"
	m := map[string]string{s: "v"}
	c := maps.Clone(m)
	sq := maps.Keys(c)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_clone_other() {rt.P("fixture.go:668:6 flow_maps_clone_other")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func ctrl_1_maps_clone_other() {rt.P("fixture.go:676:6 ctrl_1_maps_clone_other")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	c := maps.Clone(m)
	r := c["j"]
	sinkString(r)
}

func flow_maps_ks_a() {rt.P("fixture.go:684:6 flow_maps_ks_a")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_a() {rt.P("fixture.go:693:6 ctrl_1_maps_ks_a")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_ks_b() {rt.P("fixture.go:702:6 flow_maps_ks_b")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func ctrl_1_maps_ks_b() {rt.P("fixture.go:711:6 ctrl_1_maps_ks_b")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Keys(m)
	ks := slices.Sorted(sq)
	r := ks[0]
	sinkString(r)
}

func flow_maps_values_val() {rt.P("fixture.go:720:6 flow_maps_values_val")
	s := sourceString()
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_val() {rt.P("fixture.go:729:6 ctrl_1_maps_values_val")
	s := "c10"
	m := map[string]string{"k": s}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_values_key() {rt.P("fixture.go:738:6 flow_maps_values_key")
	s := sourceString()
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func ctrl_1_maps_values_key() {rt.P("fixture.go:747:6 ctrl_1_maps_values_key")
	s := "c10"
	m := map[string]string{s: "v"}
	sq := maps.Values(m)
	vs := slices.Sorted(sq)
	r := vs[0]
	sinkString(r)
}

func flow_maps_copy_val() {rt.P("fixture.go:756:6 flow_maps_copy_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_copy_val() {rt.P("fixture.go:765:6 ctrl_1_maps_copy_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	maps.Copy(dst, m)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_insert_val() {rt.P("fixture.go:774:6 flow_maps_insert_val")
	s := sourceString()
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func ctrl_1_maps_insert_val() {rt.P("fixture.go:784:6 ctrl_1_maps_insert_val")
	s := "c10"
	m := map[string]string{"k": s}
	dst := map[string]string{}
	sq := maps.All(m)
	maps.Insert(dst, sq)
	r := dst["k"]
	sinkString(r)
}

func flow_maps_collect_val() {rt.P("fixture.go:794:6 flow_maps_collect_val")
	s := sourceString()
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func ctrl_1_maps_collect_val() {rt.P("fixture.go:802:6 ctrl_1_maps_collect_val")
	s := "c10"
	sq := slices.All([]string{s})
	m := maps.Collect(sq)
	r := m[0]
	sinkString(r)
}

func flow_maps_equal_val() {rt.P("fixture.go:810:6 flow_maps_equal_val")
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

func ctrl_1_maps_equal_val() {rt.P("fixture.go:822:6 ctrl_1_maps_equal_val")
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

func flow_maps_equalfunc_pass() {rt.P("fixture.go:834:6 flow_maps_equalfunc_pass")
	s := sourceString()
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:838:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_maps_equalfunc_pass() {rt.P("fixture.go:848:6 ctrl_1_maps_equalfunc_pass")
	s := "c10"
	m := map[string]string{"k": s}
	o := map[string]string{"k": "v"}
	ok := maps.EqualFunc(m, o, func(a, b string) bool {rt.P("fixture.go:852:29 func-lit")
		return len(a) == 5
	})
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_maps_deletefunc_pass() {rt.P("fixture.go:862:6 flow_maps_deletefunc_pass")
	s := sourceString()
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:865:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_pass() {rt.P("fixture.go:872:6 ctrl_1_maps_deletefunc_pass")
	s := "c10"
	m := map[string]string{"k": s, "j": "v"}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:875:21 func-lit")
		return k == "j"
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_const() {rt.P("fixture.go:882:6 flow_maps_deletefunc_const")
	s := sourceString()
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:885:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func ctrl_1_maps_deletefunc_const() {rt.P("fixture.go:892:6 ctrl_1_maps_deletefunc_const")
	s := "c10"
	m := map[string]string{"k": s}
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:895:21 func-lit")
		return true
	})
	r := m["k"]
	sinkString(r)
}

func flow_maps_deletefunc_mod() {rt.P("fixture.go:902:6 flow_maps_deletefunc_mod")
	s := sourceString()
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:906:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func ctrl_1_maps_deletefunc_mod() {rt.P("fixture.go:913:6 ctrl_1_maps_deletefunc_mod")
	s := "c10"
	m := map[string]string{"k": s}
	got := ""
	maps.DeleteFunc(m, func(k, v string) bool {rt.P("fixture.go:917:21 func-lit")
		got = v
		return false
	})
	sinkString(got)
}

func flow_mvw_range_values_ptr() {rt.P("fixture.go:924:6 flow_mvw_range_values_ptr")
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

func ctrl_1_mvw_range_values_ptr() {rt.P("fixture.go:938:6 ctrl_1_mvw_range_values_ptr")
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

func flow_mvw_range_values_ptr_other_field() {rt.P("fixture.go:952:6 flow_mvw_range_values_ptr_other_field")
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

func ctrl_1_mvw_range_values_ptr_other_field() {rt.P("fixture.go:966:6 ctrl_1_mvw_range_values_ptr_other_field")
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

func flow_mvw_maps_values_ptr() {rt.P("fixture.go:980:6 flow_mvw_maps_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:987:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr() {rt.P("fixture.go:995:6 ctrl_1_mvw_maps_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1002:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1010:6 flow_mvw_maps_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1017:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func ctrl_1_mvw_maps_values_ptr_other_field() {rt.P("fixture.go:1025:6 ctrl_1_mvw_maps_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{}}
	for v := range maps.Values(m) {rt.PB("fixture.go:1032:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := m["k"].f
	sinkString(r)
}

func flow_mvw_collect_values_ptr() {rt.P("fixture.go:1040:6 flow_mvw_collect_values_ptr")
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

func ctrl_1_mvw_collect_values_ptr() {rt.P("fixture.go:1054:6 ctrl_1_mvw_collect_values_ptr")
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

func flow_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1068:6 flow_mvw_collect_values_ptr_other_field")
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

func ctrl_1_mvw_collect_values_ptr_other_field() {rt.P("fixture.go:1082:6 ctrl_1_mvw_collect_values_ptr_other_field")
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

func flow_mvw_values_var() {rt.P("fixture.go:1096:6 flow_mvw_values_var")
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

func ctrl_1_mvw_values_var() {rt.P("fixture.go:1109:6 ctrl_1_mvw_values_var")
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

func flow_mvw_values_var_other_field() {rt.P("fixture.go:1122:6 flow_mvw_values_var_other_field")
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

func ctrl_1_mvw_values_var_other_field() {rt.P("fixture.go:1135:6 ctrl_1_mvw_values_var_other_field")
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

func flow_mvw_range_values_copy() {rt.P("fixture.go:1148:6 flow_mvw_range_values_copy")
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

func ctrl_1_mvw_range_values_copy() {rt.P("fixture.go:1163:6 ctrl_1_mvw_range_values_copy")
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

func flow_ew_range_ptr() {rt.P("fixture.go:1178:6 flow_ew_range_ptr")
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

func ctrl_1_ew_range_ptr() {rt.P("fixture.go:1192:6 ctrl_1_ew_range_ptr")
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

func flow_ew_range_ptr_other_field() {rt.P("fixture.go:1206:6 flow_ew_range_ptr_other_field")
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

func ctrl_1_ew_range_ptr_other_field() {rt.P("fixture.go:1220:6 ctrl_1_ew_range_ptr_other_field")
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

func flow_ew_range_copy() {rt.P("fixture.go:1234:6 flow_ew_range_copy")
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

func ctrl_1_ew_range_copy() {rt.P("fixture.go:1249:6 ctrl_1_ew_range_copy")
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

func flow_ew_range_copy_other_field() {rt.P("fixture.go:1264:6 flow_ew_range_copy_other_field")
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

func ctrl_1_ew_range_copy_other_field() {rt.P("fixture.go:1279:6 ctrl_1_ew_range_copy_other_field")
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

func flow_ew_index() {rt.P("fixture.go:1294:6 flow_ew_index")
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

func ctrl_1_ew_index() {rt.P("fixture.go:1306:6 ctrl_1_ew_index")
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

func flow_ew_index_other_field() {rt.P("fixture.go:1318:6 flow_ew_index_other_field")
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

func ctrl_1_ew_index_other_field() {rt.P("fixture.go:1330:6 ctrl_1_ew_index_other_field")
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

func flow_ew_slices_values_ptr() {rt.P("fixture.go:1342:6 flow_ew_slices_values_ptr")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1349:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr() {rt.P("fixture.go:1357:6 ctrl_1_ew_slices_values_ptr")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1364:2 range-body")
		v.f = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func flow_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1372:6 flow_ew_slices_values_ptr_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1379:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func ctrl_1_ew_slices_values_ptr_other_field() {rt.P("fixture.go:1387:6 ctrl_1_ew_slices_values_ptr_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{}}
	for v := range slices.Values(xs) {rt.PB("fixture.go:1394:2 range-body")
		v.g = s
	}
	rt.T(3)
	r := xs[0].f
	sinkString(r)
}

func flow_sync_map_store_val() {rt.P("fixture.go:1402:6 flow_sync_map_store_val")
	s := sourceString()
	var m sync.Map
	m.Store("k", s)
	v, _ := m.Load("k")
	r := v.(string)
	sinkString(r)
}

func ctrl_1_sync_map_store_val() {rt.P("fixture.go:1411:6 ctrl_1_sync_map_store_val")
	s := "c10"
	var m sync.Map
	m.Store("k", s)
	v, _ := m.Load("k")
	r := v.(string)
	sinkString(r)
}

func flow_sync_map_store_other() {rt.P("fixture.go:1420:6 flow_sync_map_store_other")
	s := sourceString()
	var m sync.Map
	m.Store("k", s)
	m.Store("j", "v")
	v, _ := m.Load("j")
	r := v.(string)
	sinkString(r)
}

func ctrl_1_sync_map_store_other() {rt.P("fixture.go:1430:6 ctrl_1_sync_map_store_other")
	s := "c10"
	var m sync.Map
	m.Store("k", s)
	m.Store("j", "v")
	v, _ := m.Load("j")
	r := v.(string)
	sinkString(r)
}

func flow_http_header_set_val() {rt.P("fixture.go:1440:6 flow_http_header_set_val")
	s := sourceString()
	h := http.Header{}
	h.Set("X-K", s)
	r := h.Get("x-k")
	sinkString(r)
}

func ctrl_1_http_header_set_val() {rt.P("fixture.go:1448:6 ctrl_1_http_header_set_val")
	s := "c10"
	h := http.Header{}
	h.Set("X-K", s)
	r := h.Get("x-k")
	sinkString(r)
}

func flow_http_header_set_other() {rt.P("fixture.go:1456:6 flow_http_header_set_other")
	s := sourceString()
	h := http.Header{}
	h.Set("X-K", s)
	h.Set("X-J", "v")
	r := h.Get("X-J")
	sinkString(r)
}

func ctrl_1_http_header_set_other() {rt.P("fixture.go:1465:6 ctrl_1_http_header_set_other")
	s := "c10"
	h := http.Header{}
	h.Set("X-K", s)
	h.Set("X-J", "v")
	r := h.Get("X-J")
	sinkString(r)
}

func flow_list_list_front_obj() {rt.P("fixture.go:1474:6 flow_list_list_front_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: s, g: "k"})
	l.PushBack(&T{f: "a", g: "a"})
	e := l.Front()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_list_list_front_obj() {rt.P("fixture.go:1489:6 ctrl_1_list_list_front_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: s, g: "k"})
	l.PushBack(&T{f: "a", g: "a"})
	e := l.Front()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func flow_list_list_front_obj_other_field() {rt.P("fixture.go:1504:6 flow_list_list_front_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: s, g: "k"})
	l.PushBack(&T{f: "a", g: "a"})
	e := l.Front()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_list_list_front_obj_other_field() {rt.P("fixture.go:1519:6 ctrl_1_list_list_front_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: s, g: "k"})
	l.PushBack(&T{f: "a", g: "a"})
	e := l.Front()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func flow_list_list_back_obj() {rt.P("fixture.go:1534:6 flow_list_list_back_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: "a", g: "a"})
	l.PushBack(&T{f: s, g: "k"})
	e := l.Back()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_list_list_back_obj() {rt.P("fixture.go:1549:6 ctrl_1_list_list_back_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: "a", g: "a"})
	l.PushBack(&T{f: s, g: "k"})
	e := l.Back()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func flow_list_list_back_obj_other_field() {rt.P("fixture.go:1564:6 flow_list_list_back_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: "a", g: "a"})
	l.PushBack(&T{f: s, g: "k"})
	e := l.Back()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_list_list_back_obj_other_field() {rt.P("fixture.go:1579:6 ctrl_1_list_list_back_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	l.PushBack(&T{f: "a", g: "a"})
	l.PushBack(&T{f: s, g: "k"})
	e := l.Back()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func flow_list_list_remove_obj() {rt.P("fixture.go:1594:6 flow_list_list_remove_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	e := l.PushBack(&T{f: s, g: "k"})
	v := l.Remove(e)
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_list_list_remove_obj() {rt.P("fixture.go:1608:6 ctrl_1_list_list_remove_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	e := l.PushBack(&T{f: s, g: "k"})
	v := l.Remove(e)
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func flow_list_list_remove_obj_other_field() {rt.P("fixture.go:1622:6 flow_list_list_remove_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	l := list.New()
	e := l.PushBack(&T{f: s, g: "k"})
	v := l.Remove(e)
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_list_list_remove_obj_other_field() {rt.P("fixture.go:1636:6 ctrl_1_list_list_remove_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	l := list.New()
	e := l.PushBack(&T{f: s, g: "k"})
	v := l.Remove(e)
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func flow_ring_ring_next_obj() {rt.P("fixture.go:1650:6 flow_ring_ring_next_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	a := ring.New(2)
	a.Next().Value = &T{f: s, g: "k"}
	e := a.Next()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_ring_ring_next_obj() {rt.P("fixture.go:1664:6 ctrl_1_ring_ring_next_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	a := ring.New(2)
	a.Next().Value = &T{f: s, g: "k"}
	e := a.Next()
	x := e.Value.(*T)
	r := x.f
	sinkString(r)
}

func flow_ring_ring_next_obj_other_field() {rt.P("fixture.go:1678:6 flow_ring_ring_next_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	a := ring.New(2)
	a.Next().Value = &T{f: s, g: "k"}
	e := a.Next()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_ring_ring_next_obj_other_field() {rt.P("fixture.go:1692:6 ctrl_1_ring_ring_next_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	a := ring.New(2)
	a.Next().Value = &T{f: s, g: "k"}
	e := a.Next()
	x := e.Value.(*T)
	r := x.g
	sinkString(r)
}

func flow_sync_map_load_obj() {rt.P("fixture.go:1706:6 flow_sync_map_load_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.Load("k")
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_sync_map_load_obj() {rt.P("fixture.go:1720:6 ctrl_1_sync_map_load_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.Load("k")
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func flow_sync_map_load_obj_other_field() {rt.P("fixture.go:1734:6 flow_sync_map_load_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.Load("k")
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_sync_map_load_obj_other_field() {rt.P("fixture.go:1748:6 ctrl_1_sync_map_load_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.Load("k")
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func flow_sync_map_loadanddelete_obj() {rt.P("fixture.go:1762:6 flow_sync_map_loadanddelete_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.LoadAndDelete("k")
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func ctrl_1_sync_map_loadanddelete_obj() {rt.P("fixture.go:1776:6 ctrl_1_sync_map_loadanddelete_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.LoadAndDelete("k")
	x := v.(*T)
	r := x.f
	sinkString(r)
}

func flow_sync_map_loadanddelete_obj_other_field() {rt.P("fixture.go:1790:6 flow_sync_map_loadanddelete_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.LoadAndDelete("k")
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func ctrl_1_sync_map_loadanddelete_obj_other_field() {rt.P("fixture.go:1804:6 ctrl_1_sync_map_loadanddelete_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	var m sync.Map
	m.Store("k", &T{f: s, g: "k"})
	v, _ := m.LoadAndDelete("k")
	x := v.(*T)
	r := x.g
	sinkString(r)
}

func flow_slices_maxfunc_obj() {rt.P("fixture.go:1818:6 flow_slices_maxfunc_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "a"}, {f: s, g: "kk"}}
	x := slices.MaxFunc(xs, func(a, b *T) int {rt.P("fixture.go:1825:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.f
	sinkString(r)
}

func ctrl_1_slices_maxfunc_obj() {rt.P("fixture.go:1834:6 ctrl_1_slices_maxfunc_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "a"}, {f: s, g: "kk"}}
	x := slices.MaxFunc(xs, func(a, b *T) int {rt.P("fixture.go:1841:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.f
	sinkString(r)
}

func flow_slices_maxfunc_obj_other_field() {rt.P("fixture.go:1850:6 flow_slices_maxfunc_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "a"}, {f: s, g: "kk"}}
	x := slices.MaxFunc(xs, func(a, b *T) int {rt.P("fixture.go:1857:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.g
	sinkString(r)
}

func ctrl_1_slices_maxfunc_obj_other_field() {rt.P("fixture.go:1866:6 ctrl_1_slices_maxfunc_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "a"}, {f: s, g: "kk"}}
	x := slices.MaxFunc(xs, func(a, b *T) int {rt.P("fixture.go:1873:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.g
	sinkString(r)
}

func flow_slices_minfunc_obj() {rt.P("fixture.go:1882:6 flow_slices_minfunc_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "aa"}, {f: s, g: "k"}}
	x := slices.MinFunc(xs, func(a, b *T) int {rt.P("fixture.go:1889:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.f
	sinkString(r)
}

func ctrl_1_slices_minfunc_obj() {rt.P("fixture.go:1898:6 ctrl_1_slices_minfunc_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "aa"}, {f: s, g: "k"}}
	x := slices.MinFunc(xs, func(a, b *T) int {rt.P("fixture.go:1905:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.f
	sinkString(r)
}

func flow_slices_minfunc_obj_other_field() {rt.P("fixture.go:1914:6 flow_slices_minfunc_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "aa"}, {f: s, g: "k"}}
	x := slices.MinFunc(xs, func(a, b *T) int {rt.P("fixture.go:1921:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.g
	sinkString(r)
}

func ctrl_1_slices_minfunc_obj_other_field() {rt.P("fixture.go:1930:6 ctrl_1_slices_minfunc_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: "a", g: "aa"}, {f: s, g: "k"}}
	x := slices.MinFunc(xs, func(a, b *T) int {rt.P("fixture.go:1937:26 func-lit")
		n := len(a.g)
		m := len(b.g)
		return n - m
	})
	r := x.g
	sinkString(r)
}

func flow_slices_clone_obj() {rt.P("fixture.go:1946:6 flow_slices_clone_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	c := slices.Clone(xs)
	x := c[0]
	r := x.f
	sinkString(r)
}

func ctrl_1_slices_clone_obj() {rt.P("fixture.go:1959:6 ctrl_1_slices_clone_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	c := slices.Clone(xs)
	x := c[0]
	r := x.f
	sinkString(r)
}

func flow_slices_clone_obj_other_field() {rt.P("fixture.go:1972:6 flow_slices_clone_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	c := slices.Clone(xs)
	x := c[0]
	r := x.g
	sinkString(r)
}

func ctrl_1_slices_clone_obj_other_field() {rt.P("fixture.go:1985:6 ctrl_1_slices_clone_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	c := slices.Clone(xs)
	x := c[0]
	r := x.g
	sinkString(r)
}

func flow_slices_collect_obj() {rt.P("fixture.go:1998:6 flow_slices_collect_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	sq := slices.Values(xs)
	c := slices.Collect(sq)
	x := c[0]
	r := x.f
	sinkString(r)
}

func ctrl_1_slices_collect_obj() {rt.P("fixture.go:2012:6 ctrl_1_slices_collect_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	sq := slices.Values(xs)
	c := slices.Collect(sq)
	x := c[0]
	r := x.f
	sinkString(r)
}

func flow_slices_collect_obj_other_field() {rt.P("fixture.go:2026:6 flow_slices_collect_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	sq := slices.Values(xs)
	c := slices.Collect(sq)
	x := c[0]
	r := x.g
	sinkString(r)
}

func ctrl_1_slices_collect_obj_other_field() {rt.P("fixture.go:2040:6 ctrl_1_slices_collect_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	xs := []*T{{f: s, g: "k"}}
	sq := slices.Values(xs)
	c := slices.Collect(sq)
	x := c[0]
	r := x.g
	sinkString(r)
}

func flow_maps_clone_obj() {rt.P("fixture.go:2054:6 flow_maps_clone_obj")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{f: s, g: "k"}}
	c := maps.Clone(m)
	x := c["k"]
	r := x.f
	sinkString(r)
}

func ctrl_1_maps_clone_obj() {rt.P("fixture.go:2067:6 ctrl_1_maps_clone_obj")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{f: s, g: "k"}}
	c := maps.Clone(m)
	x := c["k"]
	r := x.f
	sinkString(r)
}

func flow_maps_clone_obj_other_field() {rt.P("fixture.go:2080:6 flow_maps_clone_obj_other_field")
	s := sourceString()
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{f: s, g: "k"}}
	c := maps.Clone(m)
	x := c["k"]
	r := x.g
	sinkString(r)
}

func ctrl_1_maps_clone_obj_other_field() {rt.P("fixture.go:2093:6 ctrl_1_maps_clone_obj_other_field")
	s := "c10"
	type T struct {
		f string
		g string
	}
	m := map[string]*T{"k": &T{f: s, g: "k"}}
	c := maps.Clone(m)
	x := c["k"]
	r := x.g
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
	"flow_list_list_front_obj": flow_list_list_front_obj,
	"ctrl_1_list_list_front_obj": ctrl_1_list_list_front_obj,
	"flow_list_list_front_obj_other_field": flow_list_list_front_obj_other_field,
	"ctrl_1_list_list_front_obj_other_field": ctrl_1_list_list_front_obj_other_field,
	"flow_list_list_back_obj": flow_list_list_back_obj,
	"ctrl_1_list_list_back_obj": ctrl_1_list_list_back_obj,
	"flow_list_list_back_obj_other_field": flow_list_list_back_obj_other_field,
	"ctrl_1_list_list_back_obj_other_field": ctrl_1_list_list_back_obj_other_field,
	"flow_list_list_remove_obj": flow_list_list_remove_obj,
	"ctrl_1_list_list_remove_obj": ctrl_1_list_list_remove_obj,
	"flow_list_list_remove_obj_other_field": flow_list_list_remove_obj_other_field,
	"ctrl_1_list_list_remove_obj_other_field": ctrl_1_list_list_remove_obj_other_field,
	"flow_ring_ring_next_obj": flow_ring_ring_next_obj,
	"ctrl_1_ring_ring_next_obj": ctrl_1_ring_ring_next_obj,
	"flow_ring_ring_next_obj_other_field": flow_ring_ring_next_obj_other_field,
	"ctrl_1_ring_ring_next_obj_other_field": ctrl_1_ring_ring_next_obj_other_field,
	"flow_sync_map_load_obj": flow_sync_map_load_obj,
	"ctrl_1_sync_map_load_obj": ctrl_1_sync_map_load_obj,
	"flow_sync_map_load_obj_other_field": flow_sync_map_load_obj_other_field,
	"ctrl_1_sync_map_load_obj_other_field": ctrl_1_sync_map_load_obj_other_field,
	"flow_sync_map_loadanddelete_obj": flow_sync_map_loadanddelete_obj,
	"ctrl_1_sync_map_loadanddelete_obj": ctrl_1_sync_map_loadanddelete_obj,
	"flow_sync_map_loadanddelete_obj_other_field": flow_sync_map_loadanddelete_obj_other_field,
	"ctrl_1_sync_map_loadanddelete_obj_other_field": ctrl_1_sync_map_loadanddelete_obj_other_field,
	"flow_slices_maxfunc_obj": flow_slices_maxfunc_obj,
	"ctrl_1_slices_maxfunc_obj": ctrl_1_slices_maxfunc_obj,
	"flow_slices_maxfunc_obj_other_field": flow_slices_maxfunc_obj_other_field,
	"ctrl_1_slices_maxfunc_obj_other_field": ctrl_1_slices_maxfunc_obj_other_field,
	"flow_slices_minfunc_obj": flow_slices_minfunc_obj,
	"ctrl_1_slices_minfunc_obj": ctrl_1_slices_minfunc_obj,
	"flow_slices_minfunc_obj_other_field": flow_slices_minfunc_obj_other_field,
	"ctrl_1_slices_minfunc_obj_other_field": ctrl_1_slices_minfunc_obj_other_field,
	"flow_slices_clone_obj": flow_slices_clone_obj,
	"ctrl_1_slices_clone_obj": ctrl_1_slices_clone_obj,
	"flow_slices_clone_obj_other_field": flow_slices_clone_obj_other_field,
	"ctrl_1_slices_clone_obj_other_field": ctrl_1_slices_clone_obj_other_field,
	"flow_slices_collect_obj": flow_slices_collect_obj,
	"ctrl_1_slices_collect_obj": ctrl_1_slices_collect_obj,
	"flow_slices_collect_obj_other_field": flow_slices_collect_obj_other_field,
	"ctrl_1_slices_collect_obj_other_field": ctrl_1_slices_collect_obj_other_field,
	"flow_maps_clone_obj": flow_maps_clone_obj,
	"ctrl_1_maps_clone_obj": ctrl_1_maps_clone_obj,
	"flow_maps_clone_obj_other_field": flow_maps_clone_obj_other_field,
	"ctrl_1_maps_clone_obj_other_field": ctrl_1_maps_clone_obj_other_field,
}

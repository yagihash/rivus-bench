package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"strings"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_to_upper() {rt.P("fixture.go:15:6 flow_to_upper")
	s := sourceString()
	r := strings.ToUpper(s)
	sinkString(r)
}

func ctrl_1_to_upper() {rt.P("fixture.go:21:6 ctrl_1_to_upper")
	s := "c10"
	r := strings.ToUpper(s)
	sinkString(r)
}

func flow_to_lower() {rt.P("fixture.go:27:6 flow_to_lower")
	s := sourceString()
	r := strings.ToLower(s)
	sinkString(r)
}

func ctrl_1_to_lower() {rt.P("fixture.go:33:6 ctrl_1_to_lower")
	s := "c10"
	r := strings.ToLower(s)
	sinkString(r)
}

func flow_trim_space() {rt.P("fixture.go:39:6 flow_trim_space")
	s := sourceString()
	r := strings.TrimSpace(s)
	sinkString(r)
}

func ctrl_1_trim_space() {rt.P("fixture.go:45:6 ctrl_1_trim_space")
	s := "c10"
	r := strings.TrimSpace(s)
	sinkString(r)
}

func flow_trim_prefix() {rt.P("fixture.go:51:6 flow_trim_prefix")
	s := sourceString()
	r := strings.TrimPrefix(s, "src-")
	sinkString(r)
}

func ctrl_1_trim_prefix() {rt.P("fixture.go:57:6 ctrl_1_trim_prefix")
	s := "c10"
	r := strings.TrimPrefix(s, "src-")
	sinkString(r)
}

func flow_replace_all_s() {rt.P("fixture.go:63:6 flow_replace_all_s")
	s := sourceString()
	r := strings.ReplaceAll(s, "r", "R")
	sinkString(r)
}

func ctrl_1_replace_all_s() {rt.P("fixture.go:69:6 ctrl_1_replace_all_s")
	s := "c10"
	r := strings.ReplaceAll(s, "r", "R")
	sinkString(r)
}

func flow_replace_all_new() {rt.P("fixture.go:75:6 flow_replace_all_new")
	s := sourceString()
	r := strings.ReplaceAll("abc", "b", s)
	sinkString(r)
}

func ctrl_1_replace_all_new() {rt.P("fixture.go:81:6 ctrl_1_replace_all_new")
	s := "c10"
	r := strings.ReplaceAll("abc", "b", s)
	sinkString(r)
}

func flow_replace_all_old() {rt.P("fixture.go:87:6 flow_replace_all_old")
	s := sourceString()
	r := strings.ReplaceAll("abc", s, "x")
	sinkString(r)
}

func ctrl_1_replace_all_old() {rt.P("fixture.go:93:6 ctrl_1_replace_all_old")
	s := "c10"
	r := strings.ReplaceAll("abc", s, "x")
	sinkString(r)
}

func flow_split() {rt.P("fixture.go:99:6 flow_split")
	s := sourceString()
	r := strings.Split(s, "-")[0]
	sinkString(r)
}

func ctrl_1_split() {rt.P("fixture.go:105:6 ctrl_1_split")
	s := "c10"
	r := strings.Split(s, "-")[0]
	sinkString(r)
}

func flow_join_elem() {rt.P("fixture.go:111:6 flow_join_elem")
	s := sourceString()
	r := strings.Join([]string{s}, ",")
	sinkString(r)
}

func ctrl_1_join_elem() {rt.P("fixture.go:117:6 ctrl_1_join_elem")
	s := "c10"
	r := strings.Join([]string{s}, ",")
	sinkString(r)
}

func flow_join_sep() {rt.P("fixture.go:123:6 flow_join_sep")
	s := sourceString()
	r := strings.Join([]string{"a"}, s)
	sinkString(r)
}

func ctrl_1_join_sep() {rt.P("fixture.go:129:6 ctrl_1_join_sep")
	s := "c10"
	r := strings.Join([]string{"a"}, s)
	sinkString(r)
}

func flow_cut_before() {rt.P("fixture.go:135:6 flow_cut_before")
	s := sourceString()
	before, _, _ := strings.Cut(s, "-")
	sinkString(before)
}

func ctrl_1_cut_before() {rt.P("fixture.go:141:6 ctrl_1_cut_before")
	s := "c10"
	before, _, _ := strings.Cut(s, "-")
	sinkString(before)
}

func flow_cut_after() {rt.P("fixture.go:147:6 flow_cut_after")
	s := sourceString()
	_, after, _ := strings.Cut(s, "src")
	sinkString(after)
}

func ctrl_1_cut_after() {rt.P("fixture.go:153:6 ctrl_1_cut_after")
	s := "c10"
	_, after, _ := strings.Cut(s, "src")
	sinkString(after)
}

func flow_repeat() {rt.P("fixture.go:159:6 flow_repeat")
	s := sourceString()
	r := strings.Repeat(s, 20)
	sinkString(r)
}

func ctrl_1_repeat() {rt.P("fixture.go:165:6 ctrl_1_repeat")
	s := "c10"
	r := strings.Repeat(s, 20)
	sinkString(r)
}

func flow_has_prefix() {rt.P("fixture.go:171:6 flow_has_prefix")
	s := sourceString()
	n := 0
	if strings.HasPrefix(s, "src") {
		n = 1
	}
	sink(n)
}

func ctrl_1_has_prefix() {rt.P("fixture.go:180:6 ctrl_1_has_prefix")
	s := "c10"
	n := 0
	if strings.HasPrefix(s, "src") {
		n = 1
	}
	sink(n)
}

func flow_index() {rt.P("fixture.go:189:6 flow_index")
	s := sourceString()
	n := strings.Index(s, "1")
	sink(n)
}

func ctrl_1_index() {rt.P("fixture.go:195:6 ctrl_1_index")
	s := "c10"
	n := strings.Index(s, "1")
	sink(n)
}

func flow_last_index_any() {rt.P("fixture.go:201:6 flow_last_index_any")
	s := sourceString()
	n := strings.LastIndexAny(s, "0123456789")
	sink(n)
}

func ctrl_1_last_index_any() {rt.P("fixture.go:207:6 ctrl_1_last_index_any")
	s := "c10"
	n := strings.LastIndexAny(s, "0123456789")
	sink(n)
}

func flow_len() {rt.P("fixture.go:213:6 flow_len")
	s := sourceString()
	n := len(s)
	sink(n)
}

func ctrl_1_len() {rt.P("fixture.go:219:6 ctrl_1_len")
	s := "c10"
	n := len(s)
	sink(n)
}

var flowVariants = map[string]func(){
	"flow_to_upper": flow_to_upper,
	"ctrl_1_to_upper": ctrl_1_to_upper,
	"flow_to_lower": flow_to_lower,
	"ctrl_1_to_lower": ctrl_1_to_lower,
	"flow_trim_space": flow_trim_space,
	"ctrl_1_trim_space": ctrl_1_trim_space,
	"flow_trim_prefix": flow_trim_prefix,
	"ctrl_1_trim_prefix": ctrl_1_trim_prefix,
	"flow_replace_all_s": flow_replace_all_s,
	"ctrl_1_replace_all_s": ctrl_1_replace_all_s,
	"flow_replace_all_new": flow_replace_all_new,
	"ctrl_1_replace_all_new": ctrl_1_replace_all_new,
	"flow_replace_all_old": flow_replace_all_old,
	"ctrl_1_replace_all_old": ctrl_1_replace_all_old,
	"flow_split": flow_split,
	"ctrl_1_split": ctrl_1_split,
	"flow_join_elem": flow_join_elem,
	"ctrl_1_join_elem": ctrl_1_join_elem,
	"flow_join_sep": flow_join_sep,
	"ctrl_1_join_sep": ctrl_1_join_sep,
	"flow_cut_before": flow_cut_before,
	"ctrl_1_cut_before": ctrl_1_cut_before,
	"flow_cut_after": flow_cut_after,
	"ctrl_1_cut_after": ctrl_1_cut_after,
	"flow_repeat": flow_repeat,
	"ctrl_1_repeat": ctrl_1_repeat,
	"flow_has_prefix": flow_has_prefix,
	"ctrl_1_has_prefix": ctrl_1_has_prefix,
	"flow_index": flow_index,
	"ctrl_1_index": ctrl_1_index,
	"flow_last_index_any": flow_last_index_any,
	"ctrl_1_last_index_any": ctrl_1_last_index_any,
	"flow_len": flow_len,
	"ctrl_1_len": ctrl_1_len,
}

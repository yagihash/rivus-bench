package main

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"strconv"
	"strings"
	"unicode/utf8"
)

func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sprintf_arg() {rt.P("fixture.go:18:6 flow_sprintf_arg")
	s := sourceString()
	r := fmt.Sprintf("%s", s)
	sinkString(r)
}

func ctrl_1_sprintf_arg() {rt.P("fixture.go:24:6 ctrl_1_sprintf_arg")
	s := "c10"
	r := fmt.Sprintf("%s", s)
	sinkString(r)
}

func flow_sprintf_format() {rt.P("fixture.go:30:6 flow_sprintf_format")
	s := sourceString()
	r := fmt.Sprintf(s, 1)
	sinkString(r)
}

func ctrl_1_sprintf_format() {rt.P("fixture.go:36:6 ctrl_1_sprintf_format")
	s := "c10"
	r := fmt.Sprintf(s, 1)
	sinkString(r)
}

func flow_sprintf_const() {rt.P("fixture.go:42:6 flow_sprintf_const")
	s := sourceString()
	_ = s
	r := fmt.Sprintf("%s-%d", "k", 1)
	sinkString(r)
}

func ctrl_1_sprintf_const() {rt.P("fixture.go:49:6 ctrl_1_sprintf_const")
	s := "c10"
	_ = s
	r := fmt.Sprintf("%s-%d", "k", 1)
	sinkString(r)
}

func flow_sprintf_q() {rt.P("fixture.go:56:6 flow_sprintf_q")
	s := sourceString()
	r := fmt.Sprintf("%q", s)
	sinkString(r)
}

func ctrl_1_sprintf_q() {rt.P("fixture.go:62:6 ctrl_1_sprintf_q")
	s := "c10"
	r := fmt.Sprintf("%q", s)
	sinkString(r)
}

func flow_sprintf_x() {rt.P("fixture.go:68:6 flow_sprintf_x")
	s := sourceString()
	r := fmt.Sprintf("%x", s)
	sinkString(r)
}

func ctrl_1_sprintf_x() {rt.P("fixture.go:74:6 ctrl_1_sprintf_x")
	s := "c10"
	r := fmt.Sprintf("%x", s)
	sinkString(r)
}

func flow_sprintf_v() {rt.P("fixture.go:80:6 flow_sprintf_v")
	s := sourceString()
	r := fmt.Sprintf("%v", s)
	sinkString(r)
}

func ctrl_1_sprintf_v() {rt.P("fixture.go:86:6 ctrl_1_sprintf_v")
	s := "c10"
	r := fmt.Sprintf("%v", s)
	sinkString(r)
}

func flow_sprintf_prec() {rt.P("fixture.go:92:6 flow_sprintf_prec")
	s := sourceString()
	r := fmt.Sprintf("%.4s", s)
	sinkString(r)
}

func ctrl_1_sprintf_prec() {rt.P("fixture.go:98:6 ctrl_1_sprintf_prec")
	s := "c10"
	r := fmt.Sprintf("%.4s", s)
	sinkString(r)
}

func flow_sprintf_len() {rt.P("fixture.go:104:6 flow_sprintf_len")
	s := sourceString()
	r := fmt.Sprintf("%s", s)
	n := len(r)
	sink(n)
}

func ctrl_1_sprintf_len() {rt.P("fixture.go:111:6 ctrl_1_sprintf_len")
	s := "c10"
	r := fmt.Sprintf("%s", s)
	n := len(r)
	sink(n)
}

func flow_sprintf_type() {rt.P("fixture.go:118:6 flow_sprintf_type")
	s := sourceString()
	r := fmt.Sprintf("%T", s)
	n := len(r)
	sink(n)
}

func ctrl_1_sprintf_type() {rt.P("fixture.go:125:6 ctrl_1_sprintf_type")
	s := "c10"
	r := fmt.Sprintf("%T", s)
	n := len(r)
	sink(n)
}

func flow_rune_count() {rt.P("fixture.go:132:6 flow_rune_count")
	s := sourceString()
	n := utf8.RuneCountInString(s)
	sink(n)
}

func ctrl_1_rune_count() {rt.P("fixture.go:138:6 ctrl_1_rune_count")
	s := "c10"
	n := utf8.RuneCountInString(s)
	sink(n)
}

func flow_builder_write() {rt.P("fixture.go:144:6 flow_builder_write")
	s := sourceString()
	var b strings.Builder
	b.WriteString(s)
	r := b.String()
	sinkString(r)
}

func ctrl_1_builder_write() {rt.P("fixture.go:152:6 ctrl_1_builder_write")
	s := "c10"
	var b strings.Builder
	b.WriteString(s)
	r := b.String()
	sinkString(r)
}

func flow_builder_other() {rt.P("fixture.go:160:6 flow_builder_other")
	s := sourceString()
	var b, c strings.Builder
	b.WriteString(s)
	r := c.String()
	sinkString(r)
}

func ctrl_1_builder_other() {rt.P("fixture.go:168:6 ctrl_1_builder_other")
	s := "c10"
	var b, c strings.Builder
	b.WriteString(s)
	r := c.String()
	sinkString(r)
}

func flow_itoa() {rt.P("fixture.go:176:6 flow_itoa")
	n := source()
	r := strconv.Itoa(n)
	sinkString(r)
}

func ctrl_1_itoa() {rt.P("fixture.go:182:6 ctrl_1_itoa")
	n := 10
	r := strconv.Itoa(n)
	sinkString(r)
}

func flow_quote() {rt.P("fixture.go:188:6 flow_quote")
	s := sourceString()
	r := strconv.Quote(s)
	sinkString(r)
}

func ctrl_1_quote() {rt.P("fixture.go:194:6 ctrl_1_quote")
	s := "c10"
	r := strconv.Quote(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_sprintf_arg": flow_sprintf_arg,
	"ctrl_1_sprintf_arg": ctrl_1_sprintf_arg,
	"flow_sprintf_format": flow_sprintf_format,
	"ctrl_1_sprintf_format": ctrl_1_sprintf_format,
	"flow_sprintf_const": flow_sprintf_const,
	"ctrl_1_sprintf_const": ctrl_1_sprintf_const,
	"flow_sprintf_q": flow_sprintf_q,
	"ctrl_1_sprintf_q": ctrl_1_sprintf_q,
	"flow_sprintf_x": flow_sprintf_x,
	"ctrl_1_sprintf_x": ctrl_1_sprintf_x,
	"flow_sprintf_v": flow_sprintf_v,
	"ctrl_1_sprintf_v": ctrl_1_sprintf_v,
	"flow_sprintf_prec": flow_sprintf_prec,
	"ctrl_1_sprintf_prec": ctrl_1_sprintf_prec,
	"flow_sprintf_len": flow_sprintf_len,
	"ctrl_1_sprintf_len": ctrl_1_sprintf_len,
	"flow_sprintf_type": flow_sprintf_type,
	"ctrl_1_sprintf_type": ctrl_1_sprintf_type,
	"flow_rune_count": flow_rune_count,
	"ctrl_1_rune_count": ctrl_1_rune_count,
	"flow_builder_write": flow_builder_write,
	"ctrl_1_builder_write": ctrl_1_builder_write,
	"flow_builder_other": flow_builder_other,
	"ctrl_1_builder_other": ctrl_1_builder_other,
	"flow_itoa": flow_itoa,
	"ctrl_1_itoa": ctrl_1_itoa,
	"flow_quote": flow_quote,
	"ctrl_1_quote": ctrl_1_quote,
}

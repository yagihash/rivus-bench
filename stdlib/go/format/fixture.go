package main

import (
	"bufio"
	"bytes"
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"strconv"
	"strings"
	"unicode/utf8"
)

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sprintf_arg() {rt.P("fixture.go:20:6 flow_sprintf_arg")
	s := sourceString()
	r := fmt.Sprintf("%s", s)
	sinkString(r)
}

func ctrl_1_sprintf_arg() {rt.P("fixture.go:26:6 ctrl_1_sprintf_arg")
	s := "c10"
	r := fmt.Sprintf("%s", s)
	sinkString(r)
}

func flow_sprintf_format() {rt.P("fixture.go:32:6 flow_sprintf_format")
	s := sourceString()
	r := fmt.Sprintf(s, 1)
	sinkString(r)
}

func ctrl_1_sprintf_format() {rt.P("fixture.go:38:6 ctrl_1_sprintf_format")
	s := "c10"
	r := fmt.Sprintf(s, 1)
	sinkString(r)
}

func flow_sprintf_const() {rt.P("fixture.go:44:6 flow_sprintf_const")
	s := sourceString()
	_ = s
	r := fmt.Sprintf("%s-%d", "k", 1)
	sinkString(r)
}

func ctrl_1_sprintf_const() {rt.P("fixture.go:51:6 ctrl_1_sprintf_const")
	s := "c10"
	_ = s
	r := fmt.Sprintf("%s-%d", "k", 1)
	sinkString(r)
}

func flow_sprintf_q() {rt.P("fixture.go:58:6 flow_sprintf_q")
	s := sourceString()
	r := fmt.Sprintf("%q", s)
	sinkString(r)
}

func ctrl_1_sprintf_q() {rt.P("fixture.go:64:6 ctrl_1_sprintf_q")
	s := "c10"
	r := fmt.Sprintf("%q", s)
	sinkString(r)
}

func flow_sprintf_x() {rt.P("fixture.go:70:6 flow_sprintf_x")
	s := sourceString()
	r := fmt.Sprintf("%x", s)
	sinkString(r)
}

func ctrl_1_sprintf_x() {rt.P("fixture.go:76:6 ctrl_1_sprintf_x")
	s := "c10"
	r := fmt.Sprintf("%x", s)
	sinkString(r)
}

func flow_sprintf_v() {rt.P("fixture.go:82:6 flow_sprintf_v")
	s := sourceString()
	r := fmt.Sprintf("%v", s)
	sinkString(r)
}

func ctrl_1_sprintf_v() {rt.P("fixture.go:88:6 ctrl_1_sprintf_v")
	s := "c10"
	r := fmt.Sprintf("%v", s)
	sinkString(r)
}

func flow_sprintf_prec() {rt.P("fixture.go:94:6 flow_sprintf_prec")
	s := sourceString()
	r := fmt.Sprintf("%.4s", s)
	sinkString(r)
}

func ctrl_1_sprintf_prec() {rt.P("fixture.go:100:6 ctrl_1_sprintf_prec")
	s := "c10"
	r := fmt.Sprintf("%.4s", s)
	sinkString(r)
}

func flow_sprintf_len() {rt.P("fixture.go:106:6 flow_sprintf_len")
	s := sourceString()
	r := fmt.Sprintf("%s", s)
	n := len(r)
	sink(n)
}

func ctrl_1_sprintf_len() {rt.P("fixture.go:113:6 ctrl_1_sprintf_len")
	s := "c10"
	r := fmt.Sprintf("%s", s)
	n := len(r)
	sink(n)
}

func flow_sprintf_type() {rt.P("fixture.go:120:6 flow_sprintf_type")
	s := sourceString()
	r := fmt.Sprintf("%T", s)
	n := len(r)
	sink(n)
}

func ctrl_1_sprintf_type() {rt.P("fixture.go:127:6 ctrl_1_sprintf_type")
	s := "c10"
	r := fmt.Sprintf("%T", s)
	n := len(r)
	sink(n)
}

func flow_rune_count() {rt.P("fixture.go:134:6 flow_rune_count")
	s := sourceString()
	n := utf8.RuneCountInString(s)
	sink(n)
}

func ctrl_1_rune_count() {rt.P("fixture.go:140:6 ctrl_1_rune_count")
	s := "c10"
	n := utf8.RuneCountInString(s)
	sink(n)
}

func flow_builder_write() {rt.P("fixture.go:146:6 flow_builder_write")
	s := sourceString()
	var b strings.Builder
	b.WriteString(s)
	r := b.String()
	sinkString(r)
}

func ctrl_1_builder_write() {rt.P("fixture.go:154:6 ctrl_1_builder_write")
	s := "c10"
	var b strings.Builder
	b.WriteString(s)
	r := b.String()
	sinkString(r)
}

func flow_builder_other() {rt.P("fixture.go:162:6 flow_builder_other")
	s := sourceString()
	var b, c strings.Builder
	b.WriteString(s)
	r := c.String()
	sinkString(r)
}

func ctrl_1_builder_other() {rt.P("fixture.go:170:6 ctrl_1_builder_other")
	s := "c10"
	var b, c strings.Builder
	b.WriteString(s)
	r := c.String()
	sinkString(r)
}

func flow_itoa() {rt.P("fixture.go:178:6 flow_itoa")
	n := source()
	r := strconv.Itoa(n)
	sinkString(r)
}

func ctrl_1_itoa() {rt.P("fixture.go:184:6 ctrl_1_itoa")
	n := 10
	r := strconv.Itoa(n)
	sinkString(r)
}

func flow_quote() {rt.P("fixture.go:190:6 flow_quote")
	s := sourceString()
	r := strconv.Quote(s)
	sinkString(r)
}

func ctrl_1_quote() {rt.P("fixture.go:196:6 ctrl_1_quote")
	s := "c10"
	r := strconv.Quote(s)
	sinkString(r)
}

func flow_bufio_write_string() {rt.P("fixture.go:202:6 flow_bufio_write_string")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	w.WriteString(s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bufio_write_string() {rt.P("fixture.go:212:6 ctrl_1_bufio_write_string")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	w.WriteString(s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_bufio_other() {rt.P("fixture.go:222:6 flow_bufio_other")
	s := sourceString()
	var buf, spare bytes.Buffer
	w := bufio.NewWriter(&buf)
	v := bufio.NewWriter(&spare)
	v.WriteString(s)
	v.Flush()
	w.WriteString("k")
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bufio_other() {rt.P("fixture.go:235:6 ctrl_1_bufio_other")
	s := "c10"
	var buf, spare bytes.Buffer
	w := bufio.NewWriter(&buf)
	v := bufio.NewWriter(&spare)
	v.WriteString(s)
	v.Flush()
	w.WriteString("k")
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_bufio_write_bytes() {rt.P("fixture.go:248:6 flow_bufio_write_bytes")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	w.Write(bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bufio_write_bytes() {rt.P("fixture.go:259:6 ctrl_1_bufio_write_bytes")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	w.Write(bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func putBuffered(w *bufio.Writer, v string) {rt.P("fixture.go:270:6 putBuffered")
	w.WriteString(v)
}

func flow_bufio_arg() {rt.P("fixture.go:274:6 flow_bufio_arg")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	putBuffered(w, s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bufio_arg() {rt.P("fixture.go:284:6 ctrl_1_bufio_arg")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	putBuffered(w, s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_bytes_buffer_write() {rt.P("fixture.go:294:6 flow_bytes_buffer_write")
	s := sourceString()
	var buf bytes.Buffer
	buf.WriteString(s)
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bytes_buffer_write() {rt.P("fixture.go:302:6 ctrl_1_bytes_buffer_write")
	s := "c10"
	var buf bytes.Buffer
	buf.WriteString(s)
	r := buf.String()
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
	"flow_bufio_write_string": flow_bufio_write_string,
	"ctrl_1_bufio_write_string": ctrl_1_bufio_write_string,
	"flow_bufio_other": flow_bufio_other,
	"ctrl_1_bufio_other": ctrl_1_bufio_other,
	"flow_bufio_write_bytes": flow_bufio_write_bytes,
	"ctrl_1_bufio_write_bytes": ctrl_1_bufio_write_bytes,
	"flow_bufio_arg": flow_bufio_arg,
	"ctrl_1_bufio_arg": ctrl_1_bufio_arg,
	"flow_bytes_buffer_write": flow_bytes_buffer_write,
	"ctrl_1_bytes_buffer_write": ctrl_1_bytes_buffer_write,
}

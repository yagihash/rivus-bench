package main

import (
	"bytes"
	"compress/gzip"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--gzip-reader: for each type a flow function and two controls, each of which differs from it in one line.

func flow_string() {rt.P("fixture.go:13:6 flow_string")
	var b, c bytes.Buffer
	s := sourceString()
	_ = s
	w := gzip.NewWriter(&b)
	io.WriteString(w, s)
	w.Close()
	wc := gzip.NewWriter(&c)
	io.WriteString(wc, "c20")
	wc.Close()
	r, _ := gzip.NewReader(&b)
	t, _ := io.ReadAll(r)
	sinkString(string(t))
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	var b, c bytes.Buffer
	s := sourceString()
	_ = s
	w := gzip.NewWriter(&b)
	io.WriteString(w, s)
	w.Close()
	wc := gzip.NewWriter(&c)
	io.WriteString(wc, "c20")
	wc.Close()
	r, _ := gzip.NewReader(&c)
	t, _ := io.ReadAll(r)
	sinkString(string(t))
}

func ctrl2_string() {rt.P("fixture.go:43:6 ctrl2_string")
	var b, c bytes.Buffer
	s := sourceString()
	_ = s
	w := gzip.NewWriter(&b)
	io.WriteString(w, "c20")
	w.Close()
	wc := gzip.NewWriter(&c)
	io.WriteString(wc, "c20")
	wc.Close()
	r, _ := gzip.NewReader(&b)
	t, _ := io.ReadAll(r)
	sinkString(string(t))
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}

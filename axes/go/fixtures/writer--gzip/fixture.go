package main

import (
	"bytes"
	"compress/gzip"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--gzip: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:13:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	w := gzip.NewWriter(&b)
	s := sourceString()
	io.WriteString(w, s)
	w.Close()
	r := new(gzip.Reader)
	_ = r.Reset(&b)
	t, _ := io.ReadAll(r)
	sinkString(string(t))
}

func ctrl_string() {rt.P("fixture.go:26:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	w := gzip.NewWriter(&c)
	s := sourceString()
	io.WriteString(w, s)
	w.Close()
	r := new(gzip.Reader)
	_ = r.Reset(&b)
	t, _ := io.ReadAll(r)
	sinkString(string(t))
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}

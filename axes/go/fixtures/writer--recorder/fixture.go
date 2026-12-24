package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--recorder: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:14:6 flow_string")
	rec := httptest.NewRecorder()
	var rw http.ResponseWriter = rec
	_ = rw
	var w io.Writer = rw
	s := sourceString()
	io.WriteString(w, s)
	sinkString(rec.Body.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	rec := httptest.NewRecorder()
	var rw http.ResponseWriter = rec
	_ = rw
	var w io.Writer = os.Stderr
	s := sourceString()
	io.WriteString(w, s)
	sinkString(rec.Body.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}

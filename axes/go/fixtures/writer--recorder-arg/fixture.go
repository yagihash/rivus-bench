package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--recorder-arg: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:14:6 emit")
	io.WriteString(w, s)
}

func flow_string() {rt.P("fixture.go:18:6 flow_string")
	rec := httptest.NewRecorder()
	var rw http.ResponseWriter = rec
	_ = rw
	s := sourceString()
	emit(rw, s)
	sinkString(rec.Body.String())
}

func ctrl_string() {rt.P("fixture.go:27:6 ctrl_string")
	rec := httptest.NewRecorder()
	var rw http.ResponseWriter = rec
	_ = rw
	s := sourceString()
	emit(os.Stderr, s)
	sinkString(rec.Body.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}

package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--mix-5: for each type a flow function and its control, which differs from it in one line.

type rowInt struct{ v, w int }

type dbInt struct{ rows []rowInt }

type stInt struct{ db *dbInt }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	s := stInt{db: &dbInt{rows: make([]rowInt, 2)}}
	s.db.rows[0].v = source()
	s.db.rows[0].w = 20
	sink(s.db.rows[0].v)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	s := stInt{db: &dbInt{rows: make([]rowInt, 2)}}
	s.db.rows[0].v = source()
	s.db.rows[0].w = 20
	sink(s.db.rows[0].w)
}

type rowString struct{ v, w string }

type dbString struct{ rows []rowString }

type stString struct{ db *dbString }

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	s := stString{db: &dbString{rows: make([]rowString, 2)}}
	s.db.rows[0].v = sourceString()
	s.db.rows[0].w = "c20"
	sinkString(s.db.rows[0].v)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	s := stString{db: &dbString{rows: make([]rowString, 2)}}
	s.db.rows[0].v = sourceString()
	s.db.rows[0].w = "c20"
	sinkString(s.db.rows[0].w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}

package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--mix-7: for each type a flow function and its control, which differs from it in one line.

type rowInt struct{ v, w int }

type dbInt struct{ rows []*rowInt }

type repoInt struct{ db *dbInt }

type stInt struct{ repo repoInt }

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	s := stInt{repo: repoInt{db: &dbInt{rows: []*rowInt{{}, {}}}}}
	s.repo.db.rows[0].v = source()
	s.repo.db.rows[0].w = 20
	sink(s.repo.db.rows[0].v)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	s := stInt{repo: repoInt{db: &dbInt{rows: []*rowInt{{}, {}}}}}
	s.repo.db.rows[0].v = source()
	s.repo.db.rows[0].w = 20
	sink(s.repo.db.rows[0].w)
}

type rowString struct{ v, w string }

type dbString struct{ rows []*rowString }

type repoString struct{ db *dbString }

type stString struct{ repo repoString }

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	s := stString{repo: repoString{db: &dbString{rows: []*rowString{{}, {}}}}}
	s.repo.db.rows[0].v = sourceString()
	s.repo.db.rows[0].w = "c20"
	sinkString(s.repo.db.rows[0].v)
}

func ctrl_string() {rt.P("fixture.go:44:6 ctrl_string")
	s := stString{repo: repoString{db: &dbString{rows: []*rowString{{}, {}}}}}
	s.repo.db.rows[0].v = sourceString()
	s.repo.db.rows[0].w = "c20"
	sinkString(s.repo.db.rows[0].w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}

package main

import "example.invalid/tablelib"

func u0(cfg *tablelib.Config) {
	c := (&tablelib.T0Create{Cfg: cfg}).
		SetF0(source(0)).
		SetF1(source(3)).
		SetF2(1).
		SetF3(1).
		Save()
	sink(0, c.F0)
	(&tablelib.T0Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T0Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u0(cfg *tablelib.SConfig) {
	c := (&tablelib.ST0Create{Cfg: cfg}).
		SetF0(sourceString(0)).
		SetF1(sourceString(3)).
		SetF2("a").
		SetF3("a").
		Save()
	sinkString(0, c.F0)
	(&tablelib.ST0Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST0Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u1(cfg *tablelib.Config) {
	(&tablelib.T1Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	u := (&tablelib.T1Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(source(1)).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	sink(1, u.F0)
	(&tablelib.T1Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u1(cfg *tablelib.SConfig) {
	(&tablelib.ST1Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	u := (&tablelib.ST1Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0(sourceString(1)).
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	sinkString(1, u.F0)
	(&tablelib.ST1Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u2(cfg *tablelib.Config) {
	(&tablelib.T2Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T2Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	r := (&tablelib.T2Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", source(2))).
		Where(tablelib.EQ("f0", 1)).
		First()
	sink(2, r.F0)
}

func s_u2(cfg *tablelib.SConfig) {
	(&tablelib.ST2Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST2Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	r := (&tablelib.ST2Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", sourceString(2))).
		Where(tablelib.SEQ("f0", "a")).
		First()
	sinkString(2, r.F0)
}

func u3(cfg *tablelib.Config) {
	(&tablelib.T3Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T3Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T3Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u3(cfg *tablelib.SConfig) {
	(&tablelib.ST3Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST3Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST3Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u4(cfg *tablelib.Config) {
	(&tablelib.T4Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T4Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T4Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u4(cfg *tablelib.SConfig) {
	(&tablelib.ST4Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST4Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST4Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

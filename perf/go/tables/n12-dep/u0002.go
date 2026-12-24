package main

import "example.invalid/tablelib"

func u10(cfg *tablelib.Config) {
	(&tablelib.T10Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T10Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T10Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u10(cfg *tablelib.SConfig) {
	(&tablelib.ST10Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST10Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST10Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u11(cfg *tablelib.Config) {
	(&tablelib.T11Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T11Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T11Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u11(cfg *tablelib.SConfig) {
	(&tablelib.ST11Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST11Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST11Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

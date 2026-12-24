package main

import "example.invalid/tablelib"

func u5(cfg *tablelib.Config) {
	(&tablelib.T5Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T5Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T5Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u5(cfg *tablelib.SConfig) {
	(&tablelib.ST5Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST5Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST5Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u6(cfg *tablelib.Config) {
	(&tablelib.T6Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T6Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T6Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u6(cfg *tablelib.SConfig) {
	(&tablelib.ST6Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST6Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST6Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u7(cfg *tablelib.Config) {
	(&tablelib.T7Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T7Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T7Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u7(cfg *tablelib.SConfig) {
	(&tablelib.ST7Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST7Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST7Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u8(cfg *tablelib.Config) {
	(&tablelib.T8Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T8Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T8Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u8(cfg *tablelib.SConfig) {
	(&tablelib.ST8Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST8Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST8Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

func u9(cfg *tablelib.Config) {
	(&tablelib.T9Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T9Update{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&tablelib.T9Query{Cfg: cfg}).
		Where(tablelib.EQ("f0", 1)).
		First()
}

func s_u9(cfg *tablelib.SConfig) {
	(&tablelib.ST9Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST9Update{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&tablelib.ST9Query{Cfg: cfg}).
		Where(tablelib.SEQ("f0", "a")).
		First()
}

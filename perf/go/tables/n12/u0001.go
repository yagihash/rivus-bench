package main

func u5(cfg *Config) {
	(&T5Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T5Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T5Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u5(cfg *SConfig) {
	(&ST5Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST5Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST5Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u6(cfg *Config) {
	(&T6Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T6Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T6Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u6(cfg *SConfig) {
	(&ST6Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST6Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST6Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u7(cfg *Config) {
	(&T7Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T7Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T7Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u7(cfg *SConfig) {
	(&ST7Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST7Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST7Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u8(cfg *Config) {
	(&T8Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T8Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T8Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u8(cfg *SConfig) {
	(&ST8Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST8Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST8Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u9(cfg *Config) {
	(&T9Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T9Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T9Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u9(cfg *SConfig) {
	(&ST9Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST9Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST9Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

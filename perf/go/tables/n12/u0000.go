package main

func u0(cfg *Config) {
	c := (&T0Create{Cfg: cfg}).
		SetF0(source(0)).
		SetF1(source(3)).
		SetF2(1).
		SetF3(1).
		Save()
	sink(0, c.F0)
	(&T0Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T0Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u0(cfg *SConfig) {
	c := (&ST0Create{Cfg: cfg}).
		SetF0(sourceString(0)).
		SetF1(sourceString(3)).
		SetF2("a").
		SetF3("a").
		Save()
	sinkString(0, c.F0)
	(&ST0Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST0Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u1(cfg *Config) {
	(&T1Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	u := (&T1Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(source(1)).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	sink(1, u.F0)
	(&T1Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u1(cfg *SConfig) {
	(&ST1Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	u := (&ST1Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0(sourceString(1)).
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	sinkString(1, u.F0)
	(&ST1Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u2(cfg *Config) {
	(&T2Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T2Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	r := (&T2Query{Cfg: cfg}).
		Where(EQ("f0", source(2))).
		Where(EQ("f0", 1)).
		First()
	sink(2, r.F0)
}

func s_u2(cfg *SConfig) {
	(&ST2Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST2Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	r := (&ST2Query{Cfg: cfg}).
		Where(SEQ("f0", sourceString(2))).
		Where(SEQ("f0", "a")).
		First()
	sinkString(2, r.F0)
}

func u3(cfg *Config) {
	(&T3Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T3Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T3Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u3(cfg *SConfig) {
	(&ST3Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST3Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST3Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u4(cfg *Config) {
	(&T4Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T4Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T4Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u4(cfg *SConfig) {
	(&ST4Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST4Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST4Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

package main

func u10(cfg *Config) {
	(&T10Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T10Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T10Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u10(cfg *SConfig) {
	(&ST10Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST10Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST10Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

func u11(cfg *Config) {
	(&T11Create{Cfg: cfg}).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T11Update{Cfg: cfg}).
		Where(EQ("f0", 1)).
		SetF0(1).
		SetF1(1).
		SetF2(1).
		SetF3(1).
		Save()
	(&T11Query{Cfg: cfg}).
		Where(EQ("f0", 1)).
		First()
}

func s_u11(cfg *SConfig) {
	(&ST11Create{Cfg: cfg}).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST11Update{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		SetF0("a").
		SetF1("a").
		SetF2("a").
		SetF3("a").
		Save()
	(&ST11Query{Cfg: cfg}).
		Where(SEQ("f0", "a")).
		First()
}

package tablelib

type T10 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T10) assign(fields []Field) {
	for _, f := range fields {
		switch f.Column {
		case "f0":
			e.F0 = f.Value.(int)
		case "f1":
			e.F1 = f.Value.(int)
		case "f2":
			e.F2 = f.Value.(int)
		case "f3":
			e.F3 = f.Value.(int)
		}
	}
}

type T10Mutation struct {
	f0    int
	f1    int
	f2    int
	f3    int
	hasF0 bool
	hasF1 bool
	hasF2 bool
	hasF3 bool
	preds []Pred
}

func (m *T10Mutation) Spec() *Spec {
	s := &Spec{Table: "t10", Preds: m.preds, Edges: []Edge{{"t11"}}}
	if m.hasF0 {
		s.Fields = append(s.Fields, Field{"f0", m.f0})
	}
	if m.hasF1 {
		s.Fields = append(s.Fields, Field{"f1", m.f1})
	}
	if m.hasF2 {
		s.Fields = append(s.Fields, Field{"f2", m.f2})
	}
	if m.hasF3 {
		s.Fields = append(s.Fields, Field{"f3", m.f3})
	}
	return s
}

type T10Create struct {
	Cfg *Config
	m   T10Mutation
}

func (b *T10Create) SetF0(v int) *T10Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T10Create) SetF1(v int) *T10Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T10Create) SetF2(v int) *T10Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T10Create) SetF3(v int) *T10Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T10Create) Save() *T10 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T10{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T10)
}

type T10Update struct {
	Cfg *Config
	m   T10Mutation
}

func (b *T10Update) Where(p Pred) *T10Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T10Update) SetF0(v int) *T10Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T10Update) SetF1(v int) *T10Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T10Update) SetF2(v int) *T10Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T10Update) SetF3(v int) *T10Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T10Update) Save() *T10 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T10{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T10)
}

type T10Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T10Query) Where(p Pred) *T10Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T10Query) First() *T10 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T10{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t10", Query: true, Preds: q.preds, Edges: []Edge{{"t11"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T10)
}

type ST10 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST10) assign(fields []SField) {
	for _, f := range fields {
		switch f.Column {
		case "f0":
			e.F0 = f.Value.(string)
		case "f1":
			e.F1 = f.Value.(string)
		case "f2":
			e.F2 = f.Value.(string)
		case "f3":
			e.F3 = f.Value.(string)
		}
	}
}

type ST10Mutation struct {
	f0    string
	f1    string
	f2    string
	f3    string
	hasF0 bool
	hasF1 bool
	hasF2 bool
	hasF3 bool
	preds []SPred
}

func (m *ST10Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t10", Preds: m.preds, Edges: []SEdge{{"t11"}}}
	if m.hasF0 {
		s.Fields = append(s.Fields, SField{"f0", m.f0})
	}
	if m.hasF1 {
		s.Fields = append(s.Fields, SField{"f1", m.f1})
	}
	if m.hasF2 {
		s.Fields = append(s.Fields, SField{"f2", m.f2})
	}
	if m.hasF3 {
		s.Fields = append(s.Fields, SField{"f3", m.f3})
	}
	return s
}

type ST10Create struct {
	Cfg *SConfig
	m   ST10Mutation
}

func (b *ST10Create) SetF0(v string) *ST10Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST10Create) SetF1(v string) *ST10Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST10Create) SetF2(v string) *ST10Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST10Create) SetF3(v string) *ST10Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST10Create) Save() *ST10 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST10{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST10)
}

type ST10Update struct {
	Cfg *SConfig
	m   ST10Mutation
}

func (b *ST10Update) Where(p SPred) *ST10Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST10Update) SetF0(v string) *ST10Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST10Update) SetF1(v string) *ST10Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST10Update) SetF2(v string) *ST10Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST10Update) SetF3(v string) *ST10Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST10Update) Save() *ST10 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST10{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST10)
}

type ST10Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST10Query) Where(p SPred) *ST10Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST10Query) First() *ST10 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST10{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t10", Query: true, Preds: q.preds, Edges: []SEdge{{"t11"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST10)
}

type T11 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T11) assign(fields []Field) {
	for _, f := range fields {
		switch f.Column {
		case "f0":
			e.F0 = f.Value.(int)
		case "f1":
			e.F1 = f.Value.(int)
		case "f2":
			e.F2 = f.Value.(int)
		case "f3":
			e.F3 = f.Value.(int)
		}
	}
}

type T11Mutation struct {
	f0    int
	f1    int
	f2    int
	f3    int
	hasF0 bool
	hasF1 bool
	hasF2 bool
	hasF3 bool
	preds []Pred
}

func (m *T11Mutation) Spec() *Spec {
	s := &Spec{Table: "t11", Preds: m.preds, Edges: []Edge{{"t0"}}}
	if m.hasF0 {
		s.Fields = append(s.Fields, Field{"f0", m.f0})
	}
	if m.hasF1 {
		s.Fields = append(s.Fields, Field{"f1", m.f1})
	}
	if m.hasF2 {
		s.Fields = append(s.Fields, Field{"f2", m.f2})
	}
	if m.hasF3 {
		s.Fields = append(s.Fields, Field{"f3", m.f3})
	}
	return s
}

type T11Create struct {
	Cfg *Config
	m   T11Mutation
}

func (b *T11Create) SetF0(v int) *T11Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T11Create) SetF1(v int) *T11Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T11Create) SetF2(v int) *T11Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T11Create) SetF3(v int) *T11Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T11Create) Save() *T11 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T11{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T11)
}

type T11Update struct {
	Cfg *Config
	m   T11Mutation
}

func (b *T11Update) Where(p Pred) *T11Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T11Update) SetF0(v int) *T11Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T11Update) SetF1(v int) *T11Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T11Update) SetF2(v int) *T11Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T11Update) SetF3(v int) *T11Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T11Update) Save() *T11 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T11{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T11)
}

type T11Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T11Query) Where(p Pred) *T11Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T11Query) First() *T11 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T11{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t11", Query: true, Preds: q.preds, Edges: []Edge{{"t0"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T11)
}

type ST11 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST11) assign(fields []SField) {
	for _, f := range fields {
		switch f.Column {
		case "f0":
			e.F0 = f.Value.(string)
		case "f1":
			e.F1 = f.Value.(string)
		case "f2":
			e.F2 = f.Value.(string)
		case "f3":
			e.F3 = f.Value.(string)
		}
	}
}

type ST11Mutation struct {
	f0    string
	f1    string
	f2    string
	f3    string
	hasF0 bool
	hasF1 bool
	hasF2 bool
	hasF3 bool
	preds []SPred
}

func (m *ST11Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t11", Preds: m.preds, Edges: []SEdge{{"t0"}}}
	if m.hasF0 {
		s.Fields = append(s.Fields, SField{"f0", m.f0})
	}
	if m.hasF1 {
		s.Fields = append(s.Fields, SField{"f1", m.f1})
	}
	if m.hasF2 {
		s.Fields = append(s.Fields, SField{"f2", m.f2})
	}
	if m.hasF3 {
		s.Fields = append(s.Fields, SField{"f3", m.f3})
	}
	return s
}

type ST11Create struct {
	Cfg *SConfig
	m   ST11Mutation
}

func (b *ST11Create) SetF0(v string) *ST11Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST11Create) SetF1(v string) *ST11Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST11Create) SetF2(v string) *ST11Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST11Create) SetF3(v string) *ST11Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST11Create) Save() *ST11 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST11{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST11)
}

type ST11Update struct {
	Cfg *SConfig
	m   ST11Mutation
}

func (b *ST11Update) Where(p SPred) *ST11Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST11Update) SetF0(v string) *ST11Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST11Update) SetF1(v string) *ST11Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST11Update) SetF2(v string) *ST11Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST11Update) SetF3(v string) *ST11Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST11Update) Save() *ST11 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST11{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST11)
}

type ST11Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST11Query) Where(p SPred) *ST11Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST11Query) First() *ST11 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST11{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t11", Query: true, Preds: q.preds, Edges: []SEdge{{"t0"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST11)
}

package tablelib

type T5 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T5) assign(fields []Field) {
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

type T5Mutation struct {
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

func (m *T5Mutation) Spec() *Spec {
	s := &Spec{Table: "t5", Preds: m.preds, Edges: []Edge{{"t6"}}}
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

type T5Create struct {
	Cfg *Config
	m   T5Mutation
}

func (b *T5Create) SetF0(v int) *T5Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T5Create) SetF1(v int) *T5Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T5Create) SetF2(v int) *T5Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T5Create) SetF3(v int) *T5Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T5Create) Save() *T5 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T5{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T5)
}

type T5Update struct {
	Cfg *Config
	m   T5Mutation
}

func (b *T5Update) Where(p Pred) *T5Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T5Update) SetF0(v int) *T5Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T5Update) SetF1(v int) *T5Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T5Update) SetF2(v int) *T5Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T5Update) SetF3(v int) *T5Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T5Update) Save() *T5 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T5{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T5)
}

type T5Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T5Query) Where(p Pred) *T5Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T5Query) First() *T5 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T5{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t5", Query: true, Preds: q.preds, Edges: []Edge{{"t6"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T5)
}

type ST5 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST5) assign(fields []SField) {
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

type ST5Mutation struct {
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

func (m *ST5Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t5", Preds: m.preds, Edges: []SEdge{{"t6"}}}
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

type ST5Create struct {
	Cfg *SConfig
	m   ST5Mutation
}

func (b *ST5Create) SetF0(v string) *ST5Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST5Create) SetF1(v string) *ST5Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST5Create) SetF2(v string) *ST5Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST5Create) SetF3(v string) *ST5Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST5Create) Save() *ST5 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST5{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST5)
}

type ST5Update struct {
	Cfg *SConfig
	m   ST5Mutation
}

func (b *ST5Update) Where(p SPred) *ST5Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST5Update) SetF0(v string) *ST5Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST5Update) SetF1(v string) *ST5Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST5Update) SetF2(v string) *ST5Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST5Update) SetF3(v string) *ST5Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST5Update) Save() *ST5 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST5{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST5)
}

type ST5Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST5Query) Where(p SPred) *ST5Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST5Query) First() *ST5 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST5{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t5", Query: true, Preds: q.preds, Edges: []SEdge{{"t6"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST5)
}

type T6 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T6) assign(fields []Field) {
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

type T6Mutation struct {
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

func (m *T6Mutation) Spec() *Spec {
	s := &Spec{Table: "t6", Preds: m.preds, Edges: []Edge{{"t7"}}}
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

type T6Create struct {
	Cfg *Config
	m   T6Mutation
}

func (b *T6Create) SetF0(v int) *T6Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T6Create) SetF1(v int) *T6Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T6Create) SetF2(v int) *T6Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T6Create) SetF3(v int) *T6Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T6Create) Save() *T6 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T6{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T6)
}

type T6Update struct {
	Cfg *Config
	m   T6Mutation
}

func (b *T6Update) Where(p Pred) *T6Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T6Update) SetF0(v int) *T6Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T6Update) SetF1(v int) *T6Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T6Update) SetF2(v int) *T6Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T6Update) SetF3(v int) *T6Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T6Update) Save() *T6 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T6{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T6)
}

type T6Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T6Query) Where(p Pred) *T6Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T6Query) First() *T6 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T6{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t6", Query: true, Preds: q.preds, Edges: []Edge{{"t7"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T6)
}

type ST6 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST6) assign(fields []SField) {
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

type ST6Mutation struct {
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

func (m *ST6Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t6", Preds: m.preds, Edges: []SEdge{{"t7"}}}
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

type ST6Create struct {
	Cfg *SConfig
	m   ST6Mutation
}

func (b *ST6Create) SetF0(v string) *ST6Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST6Create) SetF1(v string) *ST6Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST6Create) SetF2(v string) *ST6Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST6Create) SetF3(v string) *ST6Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST6Create) Save() *ST6 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST6{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST6)
}

type ST6Update struct {
	Cfg *SConfig
	m   ST6Mutation
}

func (b *ST6Update) Where(p SPred) *ST6Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST6Update) SetF0(v string) *ST6Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST6Update) SetF1(v string) *ST6Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST6Update) SetF2(v string) *ST6Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST6Update) SetF3(v string) *ST6Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST6Update) Save() *ST6 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST6{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST6)
}

type ST6Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST6Query) Where(p SPred) *ST6Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST6Query) First() *ST6 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST6{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t6", Query: true, Preds: q.preds, Edges: []SEdge{{"t7"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST6)
}

type T7 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T7) assign(fields []Field) {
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

type T7Mutation struct {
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

func (m *T7Mutation) Spec() *Spec {
	s := &Spec{Table: "t7", Preds: m.preds, Edges: []Edge{{"t8"}}}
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

type T7Create struct {
	Cfg *Config
	m   T7Mutation
}

func (b *T7Create) SetF0(v int) *T7Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T7Create) SetF1(v int) *T7Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T7Create) SetF2(v int) *T7Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T7Create) SetF3(v int) *T7Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T7Create) Save() *T7 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T7{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T7)
}

type T7Update struct {
	Cfg *Config
	m   T7Mutation
}

func (b *T7Update) Where(p Pred) *T7Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T7Update) SetF0(v int) *T7Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T7Update) SetF1(v int) *T7Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T7Update) SetF2(v int) *T7Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T7Update) SetF3(v int) *T7Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T7Update) Save() *T7 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T7{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T7)
}

type T7Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T7Query) Where(p Pred) *T7Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T7Query) First() *T7 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T7{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t7", Query: true, Preds: q.preds, Edges: []Edge{{"t8"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T7)
}

type ST7 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST7) assign(fields []SField) {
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

type ST7Mutation struct {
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

func (m *ST7Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t7", Preds: m.preds, Edges: []SEdge{{"t8"}}}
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

type ST7Create struct {
	Cfg *SConfig
	m   ST7Mutation
}

func (b *ST7Create) SetF0(v string) *ST7Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST7Create) SetF1(v string) *ST7Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST7Create) SetF2(v string) *ST7Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST7Create) SetF3(v string) *ST7Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST7Create) Save() *ST7 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST7{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST7)
}

type ST7Update struct {
	Cfg *SConfig
	m   ST7Mutation
}

func (b *ST7Update) Where(p SPred) *ST7Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST7Update) SetF0(v string) *ST7Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST7Update) SetF1(v string) *ST7Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST7Update) SetF2(v string) *ST7Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST7Update) SetF3(v string) *ST7Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST7Update) Save() *ST7 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST7{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST7)
}

type ST7Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST7Query) Where(p SPred) *ST7Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST7Query) First() *ST7 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST7{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t7", Query: true, Preds: q.preds, Edges: []SEdge{{"t8"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST7)
}

type T8 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T8) assign(fields []Field) {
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

type T8Mutation struct {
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

func (m *T8Mutation) Spec() *Spec {
	s := &Spec{Table: "t8", Preds: m.preds, Edges: []Edge{{"t9"}}}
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

type T8Create struct {
	Cfg *Config
	m   T8Mutation
}

func (b *T8Create) SetF0(v int) *T8Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T8Create) SetF1(v int) *T8Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T8Create) SetF2(v int) *T8Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T8Create) SetF3(v int) *T8Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T8Create) Save() *T8 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T8{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T8)
}

type T8Update struct {
	Cfg *Config
	m   T8Mutation
}

func (b *T8Update) Where(p Pred) *T8Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T8Update) SetF0(v int) *T8Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T8Update) SetF1(v int) *T8Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T8Update) SetF2(v int) *T8Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T8Update) SetF3(v int) *T8Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T8Update) Save() *T8 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T8{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T8)
}

type T8Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T8Query) Where(p Pred) *T8Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T8Query) First() *T8 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T8{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t8", Query: true, Preds: q.preds, Edges: []Edge{{"t9"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T8)
}

type ST8 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST8) assign(fields []SField) {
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

type ST8Mutation struct {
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

func (m *ST8Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t8", Preds: m.preds, Edges: []SEdge{{"t9"}}}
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

type ST8Create struct {
	Cfg *SConfig
	m   ST8Mutation
}

func (b *ST8Create) SetF0(v string) *ST8Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST8Create) SetF1(v string) *ST8Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST8Create) SetF2(v string) *ST8Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST8Create) SetF3(v string) *ST8Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST8Create) Save() *ST8 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST8{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST8)
}

type ST8Update struct {
	Cfg *SConfig
	m   ST8Mutation
}

func (b *ST8Update) Where(p SPred) *ST8Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST8Update) SetF0(v string) *ST8Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST8Update) SetF1(v string) *ST8Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST8Update) SetF2(v string) *ST8Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST8Update) SetF3(v string) *ST8Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST8Update) Save() *ST8 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST8{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST8)
}

type ST8Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST8Query) Where(p SPred) *ST8Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST8Query) First() *ST8 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST8{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t8", Query: true, Preds: q.preds, Edges: []SEdge{{"t9"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST8)
}

type T9 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T9) assign(fields []Field) {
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

type T9Mutation struct {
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

func (m *T9Mutation) Spec() *Spec {
	s := &Spec{Table: "t9", Preds: m.preds, Edges: []Edge{{"t10"}}}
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

type T9Create struct {
	Cfg *Config
	m   T9Mutation
}

func (b *T9Create) SetF0(v int) *T9Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T9Create) SetF1(v int) *T9Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T9Create) SetF2(v int) *T9Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T9Create) SetF3(v int) *T9Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T9Create) Save() *T9 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T9{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T9)
}

type T9Update struct {
	Cfg *Config
	m   T9Mutation
}

func (b *T9Update) Where(p Pred) *T9Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T9Update) SetF0(v int) *T9Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T9Update) SetF1(v int) *T9Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T9Update) SetF2(v int) *T9Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T9Update) SetF3(v int) *T9Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T9Update) Save() *T9 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T9{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T9)
}

type T9Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T9Query) Where(p Pred) *T9Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T9Query) First() *T9 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T9{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t9", Query: true, Preds: q.preds, Edges: []Edge{{"t10"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T9)
}

type ST9 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST9) assign(fields []SField) {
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

type ST9Mutation struct {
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

func (m *ST9Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t9", Preds: m.preds, Edges: []SEdge{{"t10"}}}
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

type ST9Create struct {
	Cfg *SConfig
	m   ST9Mutation
}

func (b *ST9Create) SetF0(v string) *ST9Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST9Create) SetF1(v string) *ST9Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST9Create) SetF2(v string) *ST9Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST9Create) SetF3(v string) *ST9Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST9Create) Save() *ST9 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST9{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST9)
}

type ST9Update struct {
	Cfg *SConfig
	m   ST9Mutation
}

func (b *ST9Update) Where(p SPred) *ST9Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST9Update) SetF0(v string) *ST9Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST9Update) SetF1(v string) *ST9Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST9Update) SetF2(v string) *ST9Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST9Update) SetF3(v string) *ST9Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST9Update) Save() *ST9 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST9{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST9)
}

type ST9Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST9Query) Where(p SPred) *ST9Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST9Query) First() *ST9 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST9{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t9", Query: true, Preds: q.preds, Edges: []SEdge{{"t10"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST9)
}

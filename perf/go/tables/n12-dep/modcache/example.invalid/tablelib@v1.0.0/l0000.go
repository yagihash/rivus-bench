package tablelib

type Driver interface {
	Store(column string, v any) any
	Join(table string)
	First(s *Selector) any
}

type Selector struct {
	Table   string
	Columns []string
	Args    []any
}

type Pred func(*Selector)

func EQ(column string, v any) Pred {
	return func(s *Selector) {
		s.Columns = append(s.Columns, column)
		s.Args = append(s.Args, v)
	}
}

type Field struct {
	Column string
	Value  any
}

type Edge struct {
	Table string
}

type Spec struct {
	Table  string
	Query  bool
	Fields []Field
	Preds  []Pred
	Edges  []Edge
}

type Mutation interface {
	Spec() *Spec
}

type Mutator interface {
	Mutate(m Mutation) any
}

type MutateFunc func(Mutation) any

func (f MutateFunc) Mutate(m Mutation) any {
	return f(m)
}

type Querier interface {
	Query(s *Spec) any
}

type QuerierFunc func(*Spec) any

func (f QuerierFunc) Query(s *Spec) any {
	return f(s)
}

type Hook func(Mutator) Mutator

type Interceptor func(Querier) Querier

type Config struct {
	Driver Driver
	Hooks  []Hook
	Inters []Interceptor
}

func WithHooks(exec Mutator, hooks []Hook) Mutator {
	next := exec
	for i := len(hooks) - 1; i >= 0; i-- {
		next = hooks[i](next)
	}
	return next
}

func WithInters(q Querier, inters []Interceptor) Querier {
	next := q
	for i := len(inters) - 1; i >= 0; i-- {
		next = inters[i](next)
	}
	return next
}

func Execute(d Driver, s *Spec) {
	sel := &Selector{Table: s.Table}
	for _, p := range s.Preds {
		p(sel)
	}
	for _, e := range s.Edges {
		d.Join(e.Table)
	}
	if s.Query {
		s.Fields[0].Value = d.First(sel)
	}
	for j := range s.Fields {
		s.Fields[j].Value = d.Store(s.Fields[j].Column, s.Fields[j].Value)
	}
}

type SDriver interface {
	Store(column string, v any) any
	Join(table string)
	First(s *SSelector) any
}

type SSelector struct {
	Table   string
	Columns []string
	Args    []any
}

type SPred func(*SSelector)

func SEQ(column string, v any) SPred {
	return func(s *SSelector) {
		s.Columns = append(s.Columns, column)
		s.Args = append(s.Args, v)
	}
}

type SField struct {
	Column string
	Value  any
}

type SEdge struct {
	Table string
}

type SSpec struct {
	Table  string
	Query  bool
	Fields []SField
	Preds  []SPred
	Edges  []SEdge
}

type SMutation interface {
	Spec() *SSpec
}

type SMutator interface {
	Mutate(m SMutation) any
}

type SMutateFunc func(SMutation) any

func (f SMutateFunc) Mutate(m SMutation) any {
	return f(m)
}

type SQuerier interface {
	Query(s *SSpec) any
}

type SQuerierFunc func(*SSpec) any

func (f SQuerierFunc) Query(s *SSpec) any {
	return f(s)
}

type SHook func(SMutator) SMutator

type SInterceptor func(SQuerier) SQuerier

type SConfig struct {
	Driver SDriver
	Hooks  []SHook
	Inters []SInterceptor
}

func SWithHooks(exec SMutator, hooks []SHook) SMutator {
	next := exec
	for i := len(hooks) - 1; i >= 0; i-- {
		next = hooks[i](next)
	}
	return next
}

func SWithInters(q SQuerier, inters []SInterceptor) SQuerier {
	next := q
	for i := len(inters) - 1; i >= 0; i-- {
		next = inters[i](next)
	}
	return next
}

func SExecute(d SDriver, s *SSpec) {
	sel := &SSelector{Table: s.Table}
	for _, p := range s.Preds {
		p(sel)
	}
	for _, e := range s.Edges {
		d.Join(e.Table)
	}
	if s.Query {
		s.Fields[0].Value = d.First(sel)
	}
	for j := range s.Fields {
		s.Fields[j].Value = d.Store(s.Fields[j].Column, s.Fields[j].Value)
	}
}

type T0 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T0) assign(fields []Field) {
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

type T0Mutation struct {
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

func (m *T0Mutation) Spec() *Spec {
	s := &Spec{Table: "t0", Preds: m.preds, Edges: []Edge{{"t1"}}}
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

type T0Create struct {
	Cfg *Config
	m   T0Mutation
}

func (b *T0Create) SetF0(v int) *T0Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T0Create) SetF1(v int) *T0Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T0Create) SetF2(v int) *T0Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T0Create) SetF3(v int) *T0Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T0Create) Save() *T0 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T0{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T0)
}

type T0Update struct {
	Cfg *Config
	m   T0Mutation
}

func (b *T0Update) Where(p Pred) *T0Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T0Update) SetF0(v int) *T0Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T0Update) SetF1(v int) *T0Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T0Update) SetF2(v int) *T0Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T0Update) SetF3(v int) *T0Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T0Update) Save() *T0 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T0{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T0)
}

type T0Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T0Query) Where(p Pred) *T0Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T0Query) First() *T0 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T0{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t0", Query: true, Preds: q.preds, Edges: []Edge{{"t1"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T0)
}

type ST0 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST0) assign(fields []SField) {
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

type ST0Mutation struct {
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

func (m *ST0Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t0", Preds: m.preds, Edges: []SEdge{{"t1"}}}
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

type ST0Create struct {
	Cfg *SConfig
	m   ST0Mutation
}

func (b *ST0Create) SetF0(v string) *ST0Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST0Create) SetF1(v string) *ST0Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST0Create) SetF2(v string) *ST0Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST0Create) SetF3(v string) *ST0Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST0Create) Save() *ST0 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST0{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST0)
}

type ST0Update struct {
	Cfg *SConfig
	m   ST0Mutation
}

func (b *ST0Update) Where(p SPred) *ST0Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST0Update) SetF0(v string) *ST0Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST0Update) SetF1(v string) *ST0Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST0Update) SetF2(v string) *ST0Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST0Update) SetF3(v string) *ST0Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST0Update) Save() *ST0 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST0{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST0)
}

type ST0Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST0Query) Where(p SPred) *ST0Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST0Query) First() *ST0 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST0{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t0", Query: true, Preds: q.preds, Edges: []SEdge{{"t1"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST0)
}

type T1 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T1) assign(fields []Field) {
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

type T1Mutation struct {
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

func (m *T1Mutation) Spec() *Spec {
	s := &Spec{Table: "t1", Preds: m.preds, Edges: []Edge{{"t2"}}}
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

type T1Create struct {
	Cfg *Config
	m   T1Mutation
}

func (b *T1Create) SetF0(v int) *T1Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T1Create) SetF1(v int) *T1Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T1Create) SetF2(v int) *T1Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T1Create) SetF3(v int) *T1Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T1Create) Save() *T1 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T1{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T1)
}

type T1Update struct {
	Cfg *Config
	m   T1Mutation
}

func (b *T1Update) Where(p Pred) *T1Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T1Update) SetF0(v int) *T1Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T1Update) SetF1(v int) *T1Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T1Update) SetF2(v int) *T1Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T1Update) SetF3(v int) *T1Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T1Update) Save() *T1 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T1{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T1)
}

type T1Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T1Query) Where(p Pred) *T1Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T1Query) First() *T1 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T1{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t1", Query: true, Preds: q.preds, Edges: []Edge{{"t2"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T1)
}

type ST1 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST1) assign(fields []SField) {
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

type ST1Mutation struct {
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

func (m *ST1Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t1", Preds: m.preds, Edges: []SEdge{{"t2"}}}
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

type ST1Create struct {
	Cfg *SConfig
	m   ST1Mutation
}

func (b *ST1Create) SetF0(v string) *ST1Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST1Create) SetF1(v string) *ST1Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST1Create) SetF2(v string) *ST1Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST1Create) SetF3(v string) *ST1Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST1Create) Save() *ST1 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST1{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST1)
}

type ST1Update struct {
	Cfg *SConfig
	m   ST1Mutation
}

func (b *ST1Update) Where(p SPred) *ST1Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST1Update) SetF0(v string) *ST1Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST1Update) SetF1(v string) *ST1Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST1Update) SetF2(v string) *ST1Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST1Update) SetF3(v string) *ST1Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST1Update) Save() *ST1 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST1{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST1)
}

type ST1Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST1Query) Where(p SPred) *ST1Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST1Query) First() *ST1 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST1{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t1", Query: true, Preds: q.preds, Edges: []SEdge{{"t2"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST1)
}

type T2 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T2) assign(fields []Field) {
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

type T2Mutation struct {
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

func (m *T2Mutation) Spec() *Spec {
	s := &Spec{Table: "t2", Preds: m.preds, Edges: []Edge{{"t3"}}}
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

type T2Create struct {
	Cfg *Config
	m   T2Mutation
}

func (b *T2Create) SetF0(v int) *T2Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T2Create) SetF1(v int) *T2Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T2Create) SetF2(v int) *T2Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T2Create) SetF3(v int) *T2Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T2Create) Save() *T2 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T2{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T2)
}

type T2Update struct {
	Cfg *Config
	m   T2Mutation
}

func (b *T2Update) Where(p Pred) *T2Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T2Update) SetF0(v int) *T2Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T2Update) SetF1(v int) *T2Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T2Update) SetF2(v int) *T2Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T2Update) SetF3(v int) *T2Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T2Update) Save() *T2 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T2{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T2)
}

type T2Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T2Query) Where(p Pred) *T2Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T2Query) First() *T2 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T2{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t2", Query: true, Preds: q.preds, Edges: []Edge{{"t3"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T2)
}

type ST2 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST2) assign(fields []SField) {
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

type ST2Mutation struct {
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

func (m *ST2Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t2", Preds: m.preds, Edges: []SEdge{{"t3"}}}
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

type ST2Create struct {
	Cfg *SConfig
	m   ST2Mutation
}

func (b *ST2Create) SetF0(v string) *ST2Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST2Create) SetF1(v string) *ST2Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST2Create) SetF2(v string) *ST2Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST2Create) SetF3(v string) *ST2Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST2Create) Save() *ST2 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST2{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST2)
}

type ST2Update struct {
	Cfg *SConfig
	m   ST2Mutation
}

func (b *ST2Update) Where(p SPred) *ST2Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST2Update) SetF0(v string) *ST2Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST2Update) SetF1(v string) *ST2Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST2Update) SetF2(v string) *ST2Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST2Update) SetF3(v string) *ST2Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST2Update) Save() *ST2 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST2{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST2)
}

type ST2Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST2Query) Where(p SPred) *ST2Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST2Query) First() *ST2 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST2{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t2", Query: true, Preds: q.preds, Edges: []SEdge{{"t3"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST2)
}

type T3 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T3) assign(fields []Field) {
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

type T3Mutation struct {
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

func (m *T3Mutation) Spec() *Spec {
	s := &Spec{Table: "t3", Preds: m.preds, Edges: []Edge{{"t4"}}}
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

type T3Create struct {
	Cfg *Config
	m   T3Mutation
}

func (b *T3Create) SetF0(v int) *T3Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T3Create) SetF1(v int) *T3Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T3Create) SetF2(v int) *T3Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T3Create) SetF3(v int) *T3Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T3Create) Save() *T3 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T3{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T3)
}

type T3Update struct {
	Cfg *Config
	m   T3Mutation
}

func (b *T3Update) Where(p Pred) *T3Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T3Update) SetF0(v int) *T3Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T3Update) SetF1(v int) *T3Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T3Update) SetF2(v int) *T3Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T3Update) SetF3(v int) *T3Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T3Update) Save() *T3 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T3{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T3)
}

type T3Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T3Query) Where(p Pred) *T3Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T3Query) First() *T3 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T3{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t3", Query: true, Preds: q.preds, Edges: []Edge{{"t4"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T3)
}

type ST3 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST3) assign(fields []SField) {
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

type ST3Mutation struct {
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

func (m *ST3Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t3", Preds: m.preds, Edges: []SEdge{{"t4"}}}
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

type ST3Create struct {
	Cfg *SConfig
	m   ST3Mutation
}

func (b *ST3Create) SetF0(v string) *ST3Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST3Create) SetF1(v string) *ST3Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST3Create) SetF2(v string) *ST3Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST3Create) SetF3(v string) *ST3Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST3Create) Save() *ST3 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST3{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST3)
}

type ST3Update struct {
	Cfg *SConfig
	m   ST3Mutation
}

func (b *ST3Update) Where(p SPred) *ST3Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST3Update) SetF0(v string) *ST3Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST3Update) SetF1(v string) *ST3Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST3Update) SetF2(v string) *ST3Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST3Update) SetF3(v string) *ST3Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST3Update) Save() *ST3 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST3{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST3)
}

type ST3Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST3Query) Where(p SPred) *ST3Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST3Query) First() *ST3 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST3{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t3", Query: true, Preds: q.preds, Edges: []SEdge{{"t4"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST3)
}

type T4 struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (e *T4) assign(fields []Field) {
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

type T4Mutation struct {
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

func (m *T4Mutation) Spec() *Spec {
	s := &Spec{Table: "t4", Preds: m.preds, Edges: []Edge{{"t5"}}}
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

type T4Create struct {
	Cfg *Config
	m   T4Mutation
}

func (b *T4Create) SetF0(v int) *T4Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T4Create) SetF1(v int) *T4Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T4Create) SetF2(v int) *T4Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T4Create) SetF3(v int) *T4Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T4Create) Save() *T4 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T4{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T4)
}

type T4Update struct {
	Cfg *Config
	m   T4Mutation
}

func (b *T4Update) Where(p Pred) *T4Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *T4Update) SetF0(v int) *T4Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *T4Update) SetF1(v int) *T4Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *T4Update) SetF2(v int) *T4Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *T4Update) SetF3(v int) *T4Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *T4Update) Save() *T4 {
	exec := MutateFunc(func(m Mutation) any {
		s := m.Spec()
		Execute(b.Cfg.Driver, s)
		e := &T4{}
		e.assign(s.Fields)
		return e
	})
	return WithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*T4)
}

type T4Query struct {
	Cfg   *Config
	preds []Pred
}

func (q *T4Query) Where(p Pred) *T4Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *T4Query) First() *T4 {
	run := QuerierFunc(func(s *Spec) any {
		Execute(q.Cfg.Driver, s)
		e := &T4{}
		e.assign(s.Fields)
		return e
	})
	s := &Spec{Table: "t4", Query: true, Preds: q.preds, Edges: []Edge{{"t5"}}}
	s.Fields = append(s.Fields, Field{"f0", 0})
	s.Fields = append(s.Fields, Field{"f1", 0})
	s.Fields = append(s.Fields, Field{"f2", 0})
	s.Fields = append(s.Fields, Field{"f3", 0})
	return WithInters(run, q.Cfg.Inters).Query(s).(*T4)
}

type ST4 struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (e *ST4) assign(fields []SField) {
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

type ST4Mutation struct {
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

func (m *ST4Mutation) Spec() *SSpec {
	s := &SSpec{Table: "t4", Preds: m.preds, Edges: []SEdge{{"t5"}}}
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

type ST4Create struct {
	Cfg *SConfig
	m   ST4Mutation
}

func (b *ST4Create) SetF0(v string) *ST4Create {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST4Create) SetF1(v string) *ST4Create {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST4Create) SetF2(v string) *ST4Create {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST4Create) SetF3(v string) *ST4Create {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST4Create) Save() *ST4 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST4{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST4)
}

type ST4Update struct {
	Cfg *SConfig
	m   ST4Mutation
}

func (b *ST4Update) Where(p SPred) *ST4Update {
	b.m.preds = append(b.m.preds, p)
	return b
}

func (b *ST4Update) SetF0(v string) *ST4Update {
	b.m.f0, b.m.hasF0 = v, true
	return b
}

func (b *ST4Update) SetF1(v string) *ST4Update {
	b.m.f1, b.m.hasF1 = v, true
	return b
}

func (b *ST4Update) SetF2(v string) *ST4Update {
	b.m.f2, b.m.hasF2 = v, true
	return b
}

func (b *ST4Update) SetF3(v string) *ST4Update {
	b.m.f3, b.m.hasF3 = v, true
	return b
}

func (b *ST4Update) Save() *ST4 {
	exec := SMutateFunc(func(m SMutation) any {
		s := m.Spec()
		SExecute(b.Cfg.Driver, s)
		e := &ST4{}
		e.assign(s.Fields)
		return e
	})
	return SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*ST4)
}

type ST4Query struct {
	Cfg   *SConfig
	preds []SPred
}

func (q *ST4Query) Where(p SPred) *ST4Query {
	q.preds = append(q.preds, p)
	return q
}

func (q *ST4Query) First() *ST4 {
	run := SQuerierFunc(func(s *SSpec) any {
		SExecute(q.Cfg.Driver, s)
		e := &ST4{}
		e.assign(s.Fields)
		return e
	})
	s := &SSpec{Table: "t4", Query: true, Preds: q.preds, Edges: []SEdge{{"t5"}}}
	s.Fields = append(s.Fields, SField{"f0", ""})
	s.Fields = append(s.Fields, SField{"f1", ""})
	s.Fields = append(s.Fields, SField{"f2", ""})
	s.Fields = append(s.Fields, SField{"f3", ""})
	return SWithInters(run, q.Cfg.Inters).Query(s).(*ST4)
}

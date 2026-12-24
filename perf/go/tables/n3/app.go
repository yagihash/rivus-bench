package main

type driver struct{}

func (driver) Store(column string, v any) any {
	return v
}

func (driver) Join(table string) {}

func (driver) First(s *Selector) any {
	return s.Args[0]
}

func hook0(next Mutator) Mutator {
	return MutateFunc(func(m Mutation) any {
		return next.Mutate(m)
	})
}

func hook1(next Mutator) Mutator {
	return MutateFunc(func(m Mutation) any {
		return next.Mutate(m)
	})
}

func intercept(next Querier) Querier {
	return QuerierFunc(func(s *Spec) any {
		return next.Query(s)
	})
}

func newConfig() *Config {
	hooks := []Hook{
		hook0,
		hook1,
	}
	return &Config{Driver: driver{}, Hooks: hooks, Inters: []Interceptor{intercept}}
}

type s_driver struct{}

func (s_driver) Store(column string, v any) any {
	return v
}

func (s_driver) Join(table string) {}

func (s_driver) First(s *SSelector) any {
	return s.Args[0]
}

func s_hook0(next SMutator) SMutator {
	return SMutateFunc(func(m SMutation) any {
		return next.Mutate(m)
	})
}

func s_hook1(next SMutator) SMutator {
	return SMutateFunc(func(m SMutation) any {
		return next.Mutate(m)
	})
}

func s_intercept(next SQuerier) SQuerier {
	return SQuerierFunc(func(s *SSpec) any {
		return next.Query(s)
	})
}

func s_newConfig() *SConfig {
	hooks := []SHook{
		s_hook0,
		s_hook1,
	}
	return &SConfig{Driver: s_driver{}, Hooks: hooks, Inters: []SInterceptor{s_intercept}}
}

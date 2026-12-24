package main

import "example.invalid/tablelib"

type driver struct{}

func (driver) Store(column string, v any) any {
	return v
}

func (driver) Join(table string) {}

func (driver) First(s *tablelib.Selector) any {
	return s.Args[0]
}

func hook0(next tablelib.Mutator) tablelib.Mutator {
	return tablelib.MutateFunc(func(m tablelib.Mutation) any {
		return next.Mutate(m)
	})
}

func hook1(next tablelib.Mutator) tablelib.Mutator {
	return tablelib.MutateFunc(func(m tablelib.Mutation) any {
		return next.Mutate(m)
	})
}

func intercept(next tablelib.Querier) tablelib.Querier {
	return tablelib.QuerierFunc(func(s *tablelib.Spec) any {
		return next.Query(s)
	})
}

func newConfig() *tablelib.Config {
	hooks := []tablelib.Hook{
		hook0,
		hook1,
	}
	return &tablelib.Config{Driver: driver{}, Hooks: hooks, Inters: []tablelib.Interceptor{intercept}}
}

type s_driver struct{}

func (s_driver) Store(column string, v any) any {
	return v
}

func (s_driver) Join(table string) {}

func (s_driver) First(s *tablelib.SSelector) any {
	return s.Args[0]
}

func s_hook0(next tablelib.SMutator) tablelib.SMutator {
	return tablelib.SMutateFunc(func(m tablelib.SMutation) any {
		return next.Mutate(m)
	})
}

func s_hook1(next tablelib.SMutator) tablelib.SMutator {
	return tablelib.SMutateFunc(func(m tablelib.SMutation) any {
		return next.Mutate(m)
	})
}

func s_intercept(next tablelib.SQuerier) tablelib.SQuerier {
	return tablelib.SQuerierFunc(func(s *tablelib.SSpec) any {
		return next.Query(s)
	})
}

func s_newConfig() *tablelib.SConfig {
	hooks := []tablelib.SHook{
		s_hook0,
		s_hook1,
	}
	return &tablelib.SConfig{Driver: s_driver{}, Hooks: hooks, Inters: []tablelib.SInterceptor{s_intercept}}
}

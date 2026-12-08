package pipe

// Stage is a step of the pipeline: a closure, and the results it has given.
type Stage[T any] struct {
	name string
	fn   func(T) T
	seen []T
}

// NewStage makes a stage from a closure.
func NewStage[T any](name string, fn func(T) T) *Stage[T] {
	return &Stage[T]{name: name, fn: fn}
}

// Run puts v through the stage and keeps the result.
func (s *Stage[T]) Run(v T) T {
	out := s.fn(v)
	s.seen = append(s.seen, out)
	return out
}

// Last is the result of the latest Run, and the zero value before the first.
func (s *Stage[T]) Last() T {
	var zero T
	if len(s.seen) == 0 {
		return zero
	}
	return s.seen[len(s.seen)-1]
}

// Chain puts v through the stages in order.
func Chain[T any](v T, stages ...*Stage[T]) T {
	for _, s := range stages {
		v = s.Run(v)
	}
	return v
}

// Pair holds two values of different types.
type Pair[K any, V any] struct {
	Key K
	Val V
}

// Zip makes a pair.
func Zip[K, V any](k K, v V) Pair[K, V] {
	return Pair[K, V]{Key: k, Val: v}
}

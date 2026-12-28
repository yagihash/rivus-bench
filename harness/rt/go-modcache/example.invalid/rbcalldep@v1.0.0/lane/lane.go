// Package lane runs a function of the caller and returns its result, one function for each type of result.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package lane

// RunInt calls fn and returns its result.
func RunInt(fn func() int) int { return fn() }

// RunString calls fn and returns its result.
func RunString(fn func() string) string { return fn() }

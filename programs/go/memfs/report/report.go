// Package report is the visitor pipeline of a walk: a walk calls one visit for each entry, and the decorators wrap a visit in another one.
// The pipeline is built by a fold over a list of decorators, not written nested; each decorator returns a closure that captures the next
// one. A quota is a stage that carries a value with a field, and a manifest is a maker that returns closures that return closures.
package report

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/tree"
)

// Visit is what a walk calls for each entry.
type Visit func(e tree.Entry)

// Decorator wraps a visit in another one.
type Decorator func(next Visit) Visit

// Build wraps the base visit in the decorators, the first of the list outermost.
func Build(base Visit, ds []Decorator) Visit {
	v := base
	for i := len(ds) - 1; i >= 0; i-- {
		v = ds[i](v)
	}
	return v
}

// Filter passes on the entries that have a name.
func Filter() Decorator {
	return func(next Visit) Visit {
		return func(e tree.Entry) {
			if e.Name != "" {
				next(e)
			}
		}
	}
}

// Count counts the entries that it passes on.
func Count(n *int) Decorator {
	return func(next Visit) Visit {
		return func(e tree.Entry) {
			*n++
			next(e)
		}
	}
}

// Gate passes on the entries that are not called skip.
func Gate(skip string) Decorator {
	return func(next Visit) Visit {
		return func(e tree.Entry) {
			if e.Name != skip {
				next(e)
			}
		}
	}
}

// Label writes the label and the name of each entry to the audit line, and passes it on.
func Label(out model.Out, label string) Decorator {
	return func(next Visit) Visit {
		return func(e tree.Entry) {
			out.Audit(label + ":" + e.Name)
			next(e)
		}
	}
}

// Quota is a limit that a stage reports.
type Quota struct {
	Limit string
}

// Stage is a decorator with a name; a list of stages is what a caller picks from.
type Stage struct {
	Name  string
	Apply Decorator
}

// QuotaStage is a stage that writes the limit of its quota for each entry.
func QuotaStage(out model.Out, q Quota) Stage {
	return Stage{Name: "quota", Apply: func(next Visit) Visit {
		return func(e tree.Entry) {
			out.Quota(q.Limit)
			next(e)
		}
	}}
}

// Manifest is a maker: it takes the label and returns a closure that returns a closure, five levels down to the one that writes.
func Manifest(label string) func(string) func(string) func(string) func(string) func(model.Out) {
	return func(a string) func(string) func(string) func(string) func(model.Out) {
		return func(b string) func(string) func(string) func(model.Out) {
			return func(c string) func(string) func(model.Out) {
				return func(d string) func(model.Out) {
					return func(out model.Out) {
						out.Manifest(label + a + b + c + d)
					}
				}
			}
		}
	}
}

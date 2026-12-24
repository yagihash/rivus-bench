// Package graph keeps which cells each formula reads, and the order in which to compute them again.
package graph

import (
	"sort"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

// Graph holds the edges both ways: what a cell reads, and who reads it.
type Graph struct {
	reads   map[cell.Ref][]cell.Ref
	readers map[cell.Ref]map[cell.Ref]bool
}

// New makes an empty graph.
func New() *Graph {
	return &Graph{reads: map[cell.Ref][]cell.Ref{}, readers: map[cell.Ref]map[cell.Ref]bool{}}
}

// Set replaces the cells that at reads.
func (g *Graph) Set(at cell.Ref, reads []cell.Ref) {
	for _, r := range g.reads[at] {
		delete(g.readers[r], at)
	}
	g.reads[at] = reads
	for _, r := range reads {
		if g.readers[r] == nil {
			g.readers[r] = map[cell.Ref]bool{}
		}
		g.readers[r][at] = true
	}
}

// Readers lists the cells that read at, in address order.
func (g *Graph) Readers(at cell.Ref) []cell.Ref {
	var out []cell.Ref
	for r := range g.readers[at] {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return cell.Less(out[i], out[j])
	})
	return out
}

// Cycle says whether at would depend on itself if it read the given cells.
func (g *Graph) Cycle(at cell.Ref, reads []cell.Ref) bool {
	seen := map[cell.Ref]bool{}
	var visit func(r cell.Ref) bool
	visit = func(r cell.Ref) bool {
		if r == at {
			return true
		}
		if seen[r] {
			return false
		}
		seen[r] = true
		for _, next := range g.reads[r] {
			if visit(next) {
				return true
			}
		}
		return false
	}
	for _, r := range reads {
		if visit(r) {
			return true
		}
	}
	return false
}

// Order lists at and every cell that depends on it, each after all the cells it reads among them.
func (g *Graph) Order(at cell.Ref) []cell.Ref {
	seen := map[cell.Ref]bool{}
	var done []cell.Ref
	var visit func(r cell.Ref)
	visit = func(r cell.Ref) {
		if seen[r] {
			return
		}
		seen[r] = true
		for _, next := range g.Readers(r) {
			visit(next)
		}
		done = append(done, r)
	}
	visit(at)
	order := make([]cell.Ref, 0, len(done))
	for i := len(done) - 1; i >= 0; i-- {
		order = append(order, done[i])
	}
	return order
}

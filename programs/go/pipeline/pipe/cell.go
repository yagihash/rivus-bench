package pipe

// Cell is an element of the list that a marking stage works on.
type Cell struct{ Mark, Rest string }

// MarkStage is a stage function: it takes the cell i out of the list and writes its Mark.
func MarkStage(cells []Cell, i int, v string) []Cell {
	c := &cells[i]
	c.Mark = v
	return cells
}

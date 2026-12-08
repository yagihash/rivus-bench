package pipe

import "strconv"

// Rec is one record of a batch.
type Rec struct {
	ID   int
	Qty  int
	Name string
	Over bool
}

// Receiver is a consumer of the fan-out.
type Receiver interface {
	Take(r Rec)
}

// Fanout hands the record to every receiver, in the order of the slice.
func Fanout(r Rec, rs []Receiver) {
	for _, x := range rs {
		x.Take(r)
	}
}

// Agg is the aggregate of a batch: the sum of the quantities and the number of records.
type Agg struct {
	Sum int
	N   int
}

// Take adds the record.
func (a *Agg) Take(r Rec) {
	a.Sum += r.Qty
	a.N++
}

// Report returns the sum and the count.
func (a *Agg) Report() (sum, n int) {
	return a.Sum, a.N
}

// String is the text of an aggregate in the log; fmt calls it.
func (a *Agg) String() string {
	sum := strconv.Itoa(a.Sum)
	return "agg " + sum
}

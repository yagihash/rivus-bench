package pipe

import "github.com/yagihash/rivus-bench/programs/go/pipeline/fakes"

// Ingest reads the records of a batch: first the rows of the backlog, then the records of the connection. A frame of kind 1 opens a record
// (its id and name), a frame of kind 2 gives the quantity of the record opened last, and a quantity before any record is dropped.
func Ingest(c *fakes.Conn, backlog *fakes.DB) []Rec {
	var recs []Rec
	var rows []fakes.Row = backlog.Scan()
	for _, row := range rows {
		recs = append(recs, Rec{ID: row.Key, Qty: row.Qty, Name: row.Name})
	}
	start := len(recs)
	for {
		f := c.Read()
		if f.Kind <= 0 {
			break
		}
		switch f.Kind {
		case 1:
			recs = append(recs, Rec{ID: f.N, Name: f.Text})
		case 2:
			if len(recs) > start {
				recs[len(recs)-1].Qty = f.N
			}
		}
	}
	return recs
}

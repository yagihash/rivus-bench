package out

import (
	"github.com/yagihash/rivus-bench/programs/go/pipeline/fakes"
	"github.com/yagihash/rivus-bench/programs/go/pipeline/pipe"
)

// Store is the receiver that writes a row to the ledger. Label is the stage that makes the note of the row.
type Store struct {
	DB    *fakes.DB
	Label *pipe.Stage[string]
}

// Take inserts the row of the record.
func (s *Store) Take(r pipe.Rec) {
	note := s.Label.Run(kind(r))
	s.DB.Insert(fakes.Row{Key: r.ID, Name: r.Name, Qty: r.Qty, Note: note})
}

// kind is the kind of a record: the names that the store knows get the same kind as the others.
func kind(r pipe.Rec) string {
	if r.Over {
		return "big"
	}
	switch r.Name {
	case "bolt", "seed":
		return "ok"
	}
	return "ok"
}

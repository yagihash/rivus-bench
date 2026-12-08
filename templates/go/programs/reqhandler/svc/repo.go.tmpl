package svc

import (
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/req"
)

// Repo is the repository over the fake database. saved is called with every row that was written.
type Repo struct {
	db    *fakes.DB
	saved func(fakes.Row)
}

// NewRepo makes a repository over db.
func NewRepo(db *fakes.DB, saved func(fakes.Row)) *Repo {
	return &Repo{db: db, saved: saved}
}

// Find returns the row with the id as its key.
func (p *Repo) Find(id int) (fakes.Row, bool) {
	var rows []fakes.Row = p.db.Scan()
	for _, row := range rows {
		if row.Key == id {
			return row, true
		}
	}
	return fakes.Row{}, false
}

// Add inserts a new row for the item.
func (p *Repo) Add(id int, it req.Item) {
	row := fakes.Row{Key: id, Name: it.Name, Qty: it.Qty, Note: it.Note}
	p.db.Insert(row)
	{{layer "hook-add"}}p.saved(row)
}

// Update adds the quantity of the item to the row and returns the new total.
func (p *Repo) Update(old fakes.Row, it req.Item) int {
	old.Qty += it.Qty
	p.db.Update(old)
	{{layer "hook-upd"}}p.saved(old)
	return old.Qty
}

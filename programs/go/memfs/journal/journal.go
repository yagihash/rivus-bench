// Package journal is the log of what was done to the file system: a first-in first-out list of records and a cursor that reads them back.
// A journal is an interface with two implementations: the one in a database, which replays to the journal sink, and the one in memory,
// which replays to the export.
package journal

import "github.com/yagihash/rivus-bench/programs/go/memfs/model"

// Record is one thing that was done: an operation and the name it was done to.
type Record struct {
	Op   string
	Name string
}

// Journal keeps records in the order they were appended.
type Journal interface {
	Append(r Record)
	Next() Record
	Replay(out model.Out)
}

type dbJournal struct {
	recs []Record
	pos  int
}

// NewDB makes a journal that lives in a database.
func NewDB() Journal {
	return &dbJournal{}
}

func (j *dbJournal) Append(r Record) {
	j.recs = append(j.recs, r)
}

// Next returns the record at the cursor and moves the cursor on.
func (j *dbJournal) Next() Record {
	r := j.recs[j.pos]
	j.pos++
	return r
}

func (j *dbJournal) Replay(out model.Out) {
	for j.pos < len(j.recs) {
		r := j.Next()
		out.Journal(r.Op + " " + r.Name)
	}
}

type memJournal struct {
	recs []Record
}

// NewMem makes a journal that lives in memory.
func NewMem() Journal {
	return &memJournal{}
}

func (j *memJournal) Append(r Record) {
	j.recs = append(j.recs, r)
}

func (j *memJournal) Next() Record {
	r := j.recs[0]
	j.recs = j.recs[1:]
	return r
}

func (j *memJournal) Replay(out model.Out) {
	for len(j.recs) > 0 {
		r := j.Next()
		out.Export(r.Op + " " + r.Name)
	}
}

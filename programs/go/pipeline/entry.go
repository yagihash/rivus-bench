package main

import (
	"fmt"

	"github.com/yagihash/rivus-bench/programs/go/pipeline/fakes"
	"github.com/yagihash/rivus-bench/programs/go/pipeline/out"
	"github.com/yagihash/rivus-bench/programs/go/pipeline/pipe"
)

// world is what every batch finds: a backlog with one row, and a file of tags when tags is set.
func world(tags bool) (*fakes.DB, *fakes.FS) {
	backlog := &fakes.DB{}
	backlog.Insert(fakes.Row{Key: source("p-bias"), Name: "seed", Qty: 1})
	fs := &fakes.FS{}
	if tags {
		fs.WriteFile("tags", sourceString("p-tag"))
	}
	return backlog, fs
}

// feed puts two records on a connection: the first from the sources, the second with constants.
func feed() *fakes.Conn {
	c := &fakes.Conn{}
	c.Push(fakes.Frame{Kind: 1, N: source("p-id"), Text: sourceString("p-name")})
	c.Push(fakes.Frame{Kind: 2, N: source("p-qty")})
	c.Push(fakes.Frame{Kind: 1, N: 2, Text: "bolt"})
	c.Push(fakes.Frame{Kind: 2, N: 3})
	return c
}

// batch is the entry of a run: ingest, the stages, the fan-out to the store, the push and the aggregate, and the sinks that read back from the
// ledger, the wire and the aggregate. cut caps the quantity, and note is the prefix of the messages.
func batch(c *fakes.Conn, backlog *fakes.DB, fs *fakes.FS, cut int, note string) {
	tag := fs.ReadAll("tags")
	norm := pipe.NewStage("norm", func(r pipe.Rec) pipe.Rec {
		r.Name = r.Name + "/" + tag
		return r
	})
	clip := pipe.NewStage("clip", func(r pipe.Rec) pipe.Rec {
		if r.Qty > cut {
			r.Qty, r.Over = cut, true
		}
		return r
	})
	stages := []*pipe.Stage[pipe.Rec]{norm, clip}
	if d() {
		stages = stages[:1]
	}
	prefix := pipe.NewStage("prefix", func(s string) string {
		return note + ":" + s
	})
	label := pipe.NewStage("label", func(s string) string {
		return "n:" + s
	})
	db, wire, agg := &fakes.DB{}, &fakes.Conn{}, &pipe.Agg{}
	rs := []pipe.Receiver{&out.Store{DB: db, Label: label}, &out.Push{Conn: wire, Prefix: prefix}, agg}
	var recs []pipe.Rec = pipe.Ingest(c, backlog)
	for _, r := range recs {
		r = pipe.Chain(r, stages...)
		pipe.Fanout(r, rs)
	}
	var rows []fakes.Row = db.Scan()
	for _, row := range rows {
		sink("k-qty", row.Qty)
		sinkString("k-name", row.Name)
		sinkString("k-note", row.Note)
	}
	var sent []fakes.Frame = wire.Sent()
	for _, f := range sent {
		sinkString("k-push", f.Text)
	}
	total, _ := agg.Report()
	sink("k-total", total)
	finish(fs, agg)
}

// finish logs the aggregate; fmt calls its String method.
func finish(fs *fakes.FS, agg *pipe.Agg) {
	defer closeLog(fs)
	line := fmt.Sprint(agg)
	fs.Append("log", line)
}

func closeLog(fs *fakes.FS) {
	fs.Append("log", "--")
}

// batchOk runs the two records of the connection and the backlog; batchSeed runs the backlog alone, with constants for the cap and the prefix.
func batchOk() {
	backlog, fs := world(true)
	batch(feed(), backlog, fs, source("p-cut"), sourceString("p-note"))
}

func batchSeed() {
	backlog, fs := world(true)
	batch(&fakes.Conn{}, backlog, fs, 100, "n")
}

// batchCell runs a marking stage over a list of two cells and reads the Mark of each cell back.
func batchCell() {
	cells := make([]pipe.Cell, 2)
	cells = pipe.MarkStage(cells, 0, sourceString("p-cell"))
	sinkString("k-cell0", cells[0].Mark)
	sinkString("k-cell1", cells[1].Mark)
}

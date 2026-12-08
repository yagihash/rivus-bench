package main

import (
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/req"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/svc"
)

// world is what every request finds: a database with one row and a file with one line of notes.
func world() (*fakes.DB, *fakes.FS) {
	db := &fakes.DB{}
	db.Insert(fakes.Row{Key: {{source "r-key"}}source("r-key"), Name: "seed", Qty: 1})
	fs := &fakes.FS{}
	fs.WriteFile("notes", {{source "r-line"}}sourceString("r-line"))
	return db, fs
}

// request puts a request on a connection: a header frame and a body frame, in the wrong order when swap is set.
func request(id int, swap bool) *fakes.Conn {
	c := &fakes.Conn{}
	h := fakes.Frame{Kind: 1, N: id, Text: " " + {{source "r-hdr"}}sourceString("r-hdr")}
	b := fakes.Frame{Kind: 2, N: {{source "r-qty"}}source("r-qty"), Text: {{source "r-name"}}sourceString("r-name")}
	if swap {
		c.Push(b)
		c.Push(h)
	} else {
		c.Push(h)
		c.Push(b)
	}
	return c
}

// serve is the entry of a request: decode, validate, run the service, answer, audit.
func serve(c *fakes.Conn, db *fakes.DB, fs *fakes.FS) {
	out := &fakes.Conn{}
	var r req.Request
	var res svc.Result
	if !{{layer "dec"}}req.Decode(c, &r) {
		res = svc.Result{Status: 400, Body: "bad frame"}
	} else if e := req.Validate(r); e != req.OK {
		res = svc.Result{Status: e.Status(), Body: e.Text()}
	} else {
		repo := svc.NewRepo(db, func(row fakes.Row) {
			{{sink "k-qty"}}sink("k-qty", row.Qty)
			{{sink "k-name"}}sinkString("k-name", row.Name)
		})
		res = {{layer "svc"}}svc.New(repo, fs, d()).Handle(r)
	}
	respond(out, res)
	audit(fs, r, res)
}

// reqOk is a request with a new id; reqUpd names the key of the seed row, read back from the database; reqBad sends the frames in the
// wrong order.
func reqOk() {
	db, fs := world()
	serve(request({{source "r-id"}}source("r-id"), false), db, fs)
}

func reqUpd() {
	db, fs := world()
	seed := db.Scan()[0]
	c := &fakes.Conn{}
	c.Push(fakes.Frame{Kind: 1, N: seed.Key, Text: "t1"})
	c.Push(fakes.Frame{Kind: 2, N: 3, Text: "bolt"})
	serve(c, db, fs)
}

func reqBad() {
	db, fs := world()
	serve(request(7, true), db, fs)
}

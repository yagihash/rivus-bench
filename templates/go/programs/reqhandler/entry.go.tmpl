package main

import "github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"

// reqOk is the skeleton of the program: one frame goes through the three fakes. The layers come with the next pull request.
func reqOk() {
	c := &fakes.Conn{}
	c.Push(fakes.Frame{Kind: 1, N: {{source "r-id"}}source("r-id"), Text: {{source "r-name"}}sourceString("r-name")})
	f := c.Read()
	db := &fakes.DB{}
	db.Insert(fakes.Row{Key: f.N, Name: f.Text})
	row, _ := db.Get(f.N)
	fs := &fakes.FS{}
	fs.Append("audit", row.Name)
	{{sink "k-status"}}sink("k-status", row.Key)
	{{sink "k-body"}}sinkString("k-body", fs.ReadAll("audit"))
}

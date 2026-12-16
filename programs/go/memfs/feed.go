package main

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/fakes"
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
)

// request is what a client sends: its fields are the sources.
func request() model.Req {
	return model.Req{
		Name:   sourceString("s-name"),
		Other:  sourceString("s-fname2"),
		Body:   sourceString("s-body"),
		Owner:  sourceString("s-owner"),
		Group:  sourceString("s-group"),
		Mode:   sourceString("s-mode"),
		Target: sourceString("s-target"),
		Hint:   sourceString("s-hint"),
		XKey:   sourceString("s-xkey"),
		XVal:   sourceString("s-xval"),
		User:   sourceString("s-user"),
		Cwd:    sourceString("s-cwd"),
		Attr:   "owner",
		Attr2:  "colour",
	}
}

// wire sends requests over a fake connection as frames: 1 name, 2 second name, 3 body, 4 owner, 5 group, 6 mode, 7 target, 8 hint, 9 key, 10 value, 11 user, 12 cwd, 13 and 14 the attribute names, and 0
// to end a request.
func wire(rs ...model.Req) *fakes.Conn {
	c := &fakes.Conn{}
	for _, r := range rs {
		c.Push(fakes.Frame{Kind: 1, Text: r.Name})
		c.Push(fakes.Frame{Kind: 2, Text: r.Other})
		c.Push(fakes.Frame{Kind: 3, Text: r.Body})
		c.Push(fakes.Frame{Kind: 4, Text: r.Owner})
		c.Push(fakes.Frame{Kind: 5, Text: r.Group})
		c.Push(fakes.Frame{Kind: 6, Text: r.Mode})
		c.Push(fakes.Frame{Kind: 7, Text: r.Target})
		c.Push(fakes.Frame{Kind: 8, Text: r.Hint})
		c.Push(fakes.Frame{Kind: 9, Text: r.XKey})
		c.Push(fakes.Frame{Kind: 10, Text: r.XVal})
		c.Push(fakes.Frame{Kind: 11, Text: r.User})
		c.Push(fakes.Frame{Kind: 12, Text: r.Cwd})
		c.Push(fakes.Frame{Kind: 13, Text: r.Attr})
		c.Push(fakes.Frame{Kind: 14, Text: r.Attr2})
		c.Push(fakes.Frame{Kind: 0})
	}
	return c
}

// feed reads the requests back from the connection, in the order they were sent.
func feed(c *fakes.Conn) []model.Req {
	var rs []model.Req
	var r model.Req
	f := c.Read()
	for f.Kind >= 0 {
		switch f.Kind {
		case 1:
			r.Name = f.Text
		case 2:
			r.Other = f.Text
		case 3:
			r.Body = f.Text
		case 4:
			r.Owner = f.Text
		case 5:
			r.Group = f.Text
		case 6:
			r.Mode = f.Text
		case 7:
			r.Target = f.Text
		case 8:
			r.Hint = f.Text
		case 9:
			r.XKey = f.Text
		case 10:
			r.XVal = f.Text
		case 11:
			r.User = f.Text
		case 12:
			r.Cwd = f.Text
		case 13:
			r.Attr = f.Text
		case 14:
			r.Attr2 = f.Text
		default:
			rs = append(rs, r)
			r = model.Req{}
		}
		f = c.Read()
	}
	return rs
}

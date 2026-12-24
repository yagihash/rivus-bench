package main

import "github.com/yagihash/rivus-bench/programs/go/sheet/fakes"

// form is what the client typed: the texts and the numbers of the boxes on its screen.
type form struct {
	Title  string
	Item   string
	Other  string
	Label  string
	First  string
	Last   string
	Target string
	Area   string
	Qty    int
	Price  int
	Count  int
	Cost   int
	Limit  int
	Spend  int
	Raise  int
	ScoreA int
	ScoreB int
	ScoreC int
}

// submit sends the boxes of the screen as frames, one for each box, over a fake connection.
func submit() *fakes.Conn {
	c := &fakes.Conn{}
	c.Push(fakes.Frame{Kind: 1, Text: sourceString("s-title")})
	c.Push(fakes.Frame{Kind: 2, Text: sourceString("s-item")})
	c.Push(fakes.Frame{Kind: 3, Text: sourceString("s-other")})
	c.Push(fakes.Frame{Kind: 4, Text: sourceString("s-label")})
	c.Push(fakes.Frame{Kind: 5, Text: sourceString("s-first")})
	c.Push(fakes.Frame{Kind: 6, Text: sourceString("s-last")})
	c.Push(fakes.Frame{Kind: 7, Text: sourceString("s-target")})
	c.Push(fakes.Frame{Kind: 8, Text: sourceString("s-area")})
	c.Push(fakes.Frame{Kind: 9, N: source("s-qty")})
	c.Push(fakes.Frame{Kind: 10, N: source("s-price")})
	c.Push(fakes.Frame{Kind: 11, N: source("s-count")})
	c.Push(fakes.Frame{Kind: 12, N: source("s-cost")})
	c.Push(fakes.Frame{Kind: 13, N: source("s-limit")})
	c.Push(fakes.Frame{Kind: 14, N: source("s-spend")})
	c.Push(fakes.Frame{Kind: 15, N: source("s-raise")})
	c.Push(fakes.Frame{Kind: 16, N: source("s-scorea")})
	c.Push(fakes.Frame{Kind: 17, N: source("s-scoreb")})
	c.Push(fakes.Frame{Kind: 18, N: source("s-scorec")})
	return c
}

// receive reads the form back from the connection.
func receive(c *fakes.Conn) form {
	var f form
	for m := c.Read(); m.Kind >= 0; m = c.Read() {
		switch m.Kind {
		case 1:
			f.Title = m.Text
		case 2:
			f.Item = m.Text
		case 3:
			f.Other = m.Text
		case 4:
			f.Label = m.Text
		case 5:
			f.First = m.Text
		case 6:
			f.Last = m.Text
		case 7:
			f.Target = m.Text
		case 8:
			f.Area = m.Text
		case 9:
			f.Qty = m.N
		case 10:
			f.Price = m.N
		case 11:
			f.Count = m.N
		case 12:
			f.Cost = m.N
		case 13:
			f.Limit = m.N
		case 14:
			f.Spend = m.N
		case 15:
			f.Raise = m.N
		case 16:
			f.ScoreA = m.N
		case 17:
			f.ScoreB = m.N
		case 18:
			f.ScoreC = m.N
		}
	}
	return f
}

package main

import "github.com/yagihash/rivus-bench/programs/go/sheet/fakes"

// upload is what the client sent with a file: the lines of the file, and the settings it was saved with.
type upload struct {
	Lines    []string
	Heading  string
	Column   string
	Currency string
	Footer   string
	Alias    string
	Wanted   string
	Rate     int
}

// attach sends the file and its settings as frames over a fake connection.
func attach() *fakes.Conn {
	c := &fakes.Conn{}
	c.Push(fakes.Frame{Kind: 1, Text: sourceString("s-line1")})
	c.Push(fakes.Frame{Kind: 1, Text: sourceString("s-line2")})
	c.Push(fakes.Frame{Kind: 1, Text: sourceString("s-line3")})
	c.Push(fakes.Frame{Kind: 2, Text: sourceString("s-heading")})
	c.Push(fakes.Frame{Kind: 3, Text: sourceString("s-column")})
	c.Push(fakes.Frame{Kind: 4, Text: sourceString("s-currency")})
	c.Push(fakes.Frame{Kind: 5, Text: sourceString("s-footer")})
	c.Push(fakes.Frame{Kind: 6, Text: sourceString("s-alias")})
	c.Push(fakes.Frame{Kind: 7, Text: sourceString("s-wanted")})
	c.Push(fakes.Frame{Kind: 8, N: source("s-rate")})
	return c
}

// unpack reads the file and its settings back from the connection.
func unpack(c *fakes.Conn) upload {
	var u upload
	for m := c.Read(); m.Kind >= 0; m = c.Read() {
		switch m.Kind {
		case 1:
			u.Lines = append(u.Lines, m.Text)
		case 2:
			u.Heading = m.Text
		case 3:
			u.Column = m.Text
		case 4:
			u.Currency = m.Text
		case 5:
			u.Footer = m.Text
		case 6:
			u.Alias = m.Text
		case 7:
			u.Wanted = m.Text
		case 8:
			u.Rate = m.N
		}
	}
	return u
}

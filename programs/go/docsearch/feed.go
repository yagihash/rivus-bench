package main

import (
	"github.com/yagihash/rivus-bench/programs/go/docsearch/fakes"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
)

func fileName() string {
	return sourceString("s-file") + ".txt"
}

// article is the document of a scenario: its fields are the sources.
func article() model.Doc {
	return model.Doc{
		Title:  sourceString("s-title") + " Guides",
		Body:   sourceString("s-body") + " the engine",
		Tags:   []string{"docs", sourceString("s-tags")},
		Author: sourceString("s-author"),
		File:   fileName(),
	}
}

// note is a document that holds no source.
func note() model.Doc {
	return model.Doc{Title: "Notes", Body: "to do", Tags: []string{"docs"}, Author: "nobody", File: "note.txt"}
}

// ghost is the document of the mirror: no source reaches the replica.
func ghost() model.Doc {
	return model.Doc{Title: "Ghost", Body: "the copy", Tags: []string{"copy"}, Author: "nobody", File: "ghost.txt"}
}

// wire sends documents over a fake connection as frames: 1 title, 2 body, 3 tag, 4 author, 5 file, and 0 to end a document.
func wire(docs ...model.Doc) *fakes.Conn {
	c := &fakes.Conn{}
	for _, d := range docs {
		c.Push(fakes.Frame{Kind: 1, Text: d.Title})
		c.Push(fakes.Frame{Kind: 2, Text: d.Body})
		tagFrames(c, d.Tags)
		c.Push(fakes.Frame{Kind: 4, Text: d.Author})
		c.Push(fakes.Frame{Kind: 5, Text: d.File})
		c.Push(fakes.Frame{Kind: 0})
	}
	return c
}

func tagFrames(c *fakes.Conn, tags []string) {
	for _, t := range tags {
		c.Push(fakes.Frame{Kind: 3, Text: t})
	}
}

// feed reads the documents back from the connection, in the order they were sent.
func feed(c *fakes.Conn) []model.Doc {
	var docs []model.Doc
	var d model.Doc
	f := c.Read()
	for f.Kind >= 0 {
		switch f.Kind {
		case 1:
			d.Title = f.Text
		case 2:
			d.Body = f.Text
		case 3:
			d.Tags = append(d.Tags, f.Text)
		case 4:
			d.Author = f.Text
		case 5:
			d.File = f.Text
		default:
			docs = append(docs, d)
			d = model.Doc{}
		}
		f = c.Read()
	}
	return docs
}

package main

import (
	"github.com/yagihash/rivus-bench/programs/go/docsearch/fakes"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/query"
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
		Lang:   sourceString("s-lang"),
	}
}

// note is a document that holds no source.
func note() model.Doc {
	return model.Doc{Title: "Notes", Body: "to do", Tags: []string{"docs"}, Author: "nobody", File: "note.txt"}
}

// manual is the second document of the search scenarios: it holds no source.
func manual() model.Doc {
	return model.Doc{Title: "Search Manual", Body: "the search engine", Tags: []string{"docs"}, Author: "nobody", File: "manual.txt"}
}

// request is the query of a client: its words, filter, page size, sort key, boost and cursor are sources.
func request() model.Query {
	return model.Query{
		Text:   sourceString("s-query") + " guides manual \"search engine\"",
		Filter: sourceString("s-filter"),
		Size:   source("s-size"),
		Sort:   sourceString("s-sort"),
		Boost:  source("s-boost"),
		Cursor: sourceString("s-cursor"),
	}
}

// session adds who asks and the cache salt to a query: the tenant, the user and the salt are sources.
func session(q model.Query) model.Query {
	q.Tenant = sourceString("s-tenant")
	q.User = sourceString("s-user")
	q.Salt = source("s-salt")
	return q
}

// synonyms is the synonym table of the search: a query word "manual" is searched with an entry that is a source.
func synonyms() []query.Pair {
	return []query.Pair{{From: "manual", To: sourceString("s-syn")}}
}

// ghost is the document of the mirror: no source reaches the replica.
func ghost() model.Doc {
	return model.Doc{Title: "Ghost", Body: "the copy", Tags: []string{"copy"}, Author: "nobody", File: "ghost.txt"}
}

// wire sends documents over a fake connection as frames: 1 title, 2 body, 3 tag, 4 author, 5 file, 6 language hint, and 0 to end a document.
func wire(docs ...model.Doc) *fakes.Conn {
	c := &fakes.Conn{}
	for _, d := range docs {
		c.Push(fakes.Frame{Kind: 1, Text: d.Title})
		c.Push(fakes.Frame{Kind: 2, Text: d.Body})
		tagFrames(c, d.Tags)
		c.Push(fakes.Frame{Kind: 4, Text: d.Author})
		c.Push(fakes.Frame{Kind: 5, Text: d.File})
		c.Push(fakes.Frame{Kind: 6, Text: d.Lang})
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
		case 6:
			d.Lang = f.Text
		default:
			docs = append(docs, d)
			d = model.Doc{}
		}
		f = c.Read()
	}
	return docs
}

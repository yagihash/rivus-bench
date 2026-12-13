// Package model holds the types that every layer of docsearch shares: the documents that are indexed, the postings of the index, and the
// hits, queries and pages of the read side.
package model

// Doc is a document as the feed reads it. The index keeps all of it in its store; only Title and Author go into the snapshot's store section.
type Doc struct {
	ID     int
	Title  string
	Body   string
	Tags   []string
	Author string
	File   string
}

// Posting says that a term occurs in a document, at these token positions.
type Posting struct {
	Doc int
	Pos []int
}

// Hit is a document that matched a query, with its score.
type Hit struct {
	Doc   int
	Score int
	Title string
}

// Query is a parsed search: the words, an optional filter on the author, and the page size.
type Query struct {
	Text   string
	Filter string
	Size   int
}

// Page is one page of hits.
type Page struct {
	Hits  []Hit
	Total int
}

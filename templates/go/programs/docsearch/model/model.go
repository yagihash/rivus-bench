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
	Lang   string
}

// Posting says that a term occurs in a document, at these token positions.
type Posting struct {
	Doc int
	Pos []int
}

// Hit is a document that matched a query, with its score and the stored fields that the page shows: the title, the author, the file and
// the language hint with the words of the query highlighted, and the snippet of the body.
type Hit struct {
	Doc                             int
	Score                           int
	Title, Author, File, Lang, Snip string
}

// Query is a search as a client sends it: the words, a filter on the author that drops its documents, the page size, the key to sort by,
// a boost for the score, the tenant and the user who ask, the cursor of the page and a salt for the cache.
type Query struct {
	Text   string
	Filter string
	Size   int
	Sort   string
	Boost  int
	Tenant string
	User   string
	Cursor string
	Salt   int
}

// Page is one page of hits.
type Page struct {
	Hits  []Hit
	Total int
}

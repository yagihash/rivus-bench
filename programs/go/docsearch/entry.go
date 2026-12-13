package main

import (
	"github.com/yagihash/rivus-bench/programs/go/docsearch/index"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/query"
)

// dsIngest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns. The
// switches of the index are off.
func dsIngest() {
	ix := index.New(newEffects(), index.Options{Verbose: false, Dump: false})
	defer ix.Flush()
	mx := index.New(newMirror(), index.Options{})
	defer mx.Flush()
	for _, d := range feed(wire(article(), note())) {
		ix.Add(d)
	}
	mx.Add(ghost())
}

// dsUpdate indexes the document and then replaces it by a revision.
func dsUpdate() {
	ix := index.New(newEffects(), index.Options{})
	defer ix.Flush()
	id := ix.Add(article())
	for _, d := range feed(wire(article())) {
		ix.Update(id, d)
	}
}

// dsDelete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is unknown.
func dsDelete() {
	ix := index.New(newEffects(), index.Options{})
	defer ix.Flush()
	ix.Add(note())
	ix.Add(article())
	ix.RemoveFile(fileName())
	ix.RemoveFile(fileName())
}

// load indexes the documents of the search scenarios; they come over the fake connection, like those of dsIngest.
func load(ix *index.Index) {
	for _, d := range feed(wire(article(), manual(), note())) {
		ix.Add(d)
	}
}

// dsSearch runs one query of a client against the index, and the cache reports its key to the query log. The slow-query switch is off.
func dsSearch() {
	ix := index.New(muted{}, index.Options{})
	defer ix.Flush()
	load(ix)
	lg := newQlog()
	c := query.NewCache(lg.CacheKey)
	query.Search(ix, c, lg, query.Options{Slow: false}, session(request()), synonyms())
}

// dsRepeat asks one query twice of the primary tenant (the second answer is the cache's), and a constant query of the second tenant, which
// has a cache and a log of its own.
func dsRepeat() {
	ix := index.New(muted{}, index.Options{})
	defer ix.Flush()
	load(ix)
	lg := newQlog()
	lg2 := newQuiet()
	warm := query.NewCache(lg.CacheKey)
	cold := query.NewCache(lg2.CacheKey)
	q := session(model.Query{Text: "guides manual \"search engine\"", Size: 5})
	query.Search(ix, warm, lg, query.Options{}, q, nil)
	query.Search(ix, warm, lg, query.Options{}, q, nil)
	query.Search(ix, cold, lg2, query.Options{}, model.Query{Text: "engine", Size: 5, Tenant: "acme", User: "guest"}, nil)
}

package main

import (
	"github.com/yagihash/rivus-bench/programs/go/docsearch/index"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/query"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/report"
)

// dsIngest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns. The
// switches of the index are off.
func dsIngest() {
	ix := &index.Index{}
	ix.Open(newEffects(), index.Options{Verbose: false, Dump: false})
	defer ix.Flush()
	mx := &index.Index{}
	mx.Open(newMirror(), index.Options{})
	defer mx.Flush()
	for _, d := range feed(wire(article(), note())) {
		ix.Add(d)
	}
	mx.Add(ghost())
}

// dsUpdate indexes a note and then replaces it by a revision, whose title and author are sources.
func dsUpdate() {
	ix := &index.Index{}
	ix.Open(newEffects(), index.Options{})
	defer ix.Flush()
	id := ix.Add(note())
	for _, d := range feed(wire(revision())) {
		ix.Update(id, d)
	}
}

// dsDelete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is unknown.
func dsDelete() {
	ix := &index.Index{}
	ix.Open(newEffects(), index.Options{})
	defer ix.Flush()
	ix.Add(note())
	ix.Add(article())
	ix.RemoveFile(fileName())
	ix.RemoveFile(fileName())
}

// load indexes the documents of the search scenarios; they come over the fake connection, like those of dsIngest.
func load(ix *index.Index) {
	for _, d := range feed(wire(article(), manual(), note(), primer(), faq())) {
		ix.Add(d)
	}
}

// loadPlain indexes the same documents with none that holds a source: the repeat scenario asks about the cache, not about the documents.
func loadPlain(ix *index.Index) {
	for _, d := range feed(wire(ghost(), manual(), note(), primer(), faq())) {
		ix.Add(d)
	}
}

// dsSearch runs one query of a client against the index, and the cache reports its key to the query log. The slow-query switch is off.
func dsSearch() {
	ix := &index.Index{}
	ix.Open(muted{}, index.Options{})
	defer ix.Flush()
	load(ix)
	lg := newQlog()
	c := &query.Cache{Out: lg.CacheKey}
	query.Search(ix, c, lg, query.Options{Slow: false}, session(request()), synonyms())
}

// dsRepeat asks one query twice of the primary tenant (the second answer is the cache's), and a constant query of the second tenant, which
// has a cache and a log of its own.
func dsRepeat() {
	ix := &index.Index{}
	ix.Open(muted{}, index.Options{})
	defer ix.Flush()
	loadPlain(ix)
	lg := newQlog()
	lg2 := newQuiet()
	warm := &query.Cache{Out: lg.CacheKey}
	cold := &query.Cache{Out: lg2.CacheKey}
	q := session(model.Query{Text: "guides manual \"search engine\"", Size: 5})
	query.Search(ix, warm, lg, query.Options{}, q, nil)
	query.Search(ix, warm, lg, query.Options{}, q, nil)
	query.Search(ix, cold, lg2, query.Options{}, model.Query{Text: "search engine", Size: 5, Tenant: "acme", User: "guest"}, nil)
}

// dsReport reports the page of one query of the primary tenant (the page, the export, the metric and the audit line), and of a constant
// query of the second tenant, whose out keeps only the metric and the audit line. The trace switch is off.
func dsReport() {
	ix := &index.Index{}
	ix.Open(muted{}, index.Options{})
	defer ix.Flush()
	load(ix)
	q := session(request())
	pg := query.Search(ix, &query.Cache{Out: silent{}.CacheKey}, silent{}, query.Options{}, q, synonyms())
	report.Render(ix, newOutbox(), report.Options{Trace: false}, q, pg)
	second := model.Query{Text: "manual engine", Size: 5, Tenant: "acme", User: "guest"}
	pg2 := query.Search(ix, &query.Cache{Out: silent{}.CacheKey}, silent{}, query.Options{}, second, nil)
	report.Render(ix, newSidebox(), report.Options{}, second, pg2)
}

// dsMiss asks an index with no document: the page is empty, and the report is the error text.
func dsMiss() {
	ix := &index.Index{}
	ix.Open(muted{}, index.Options{})
	defer ix.Flush()
	q := session(request())
	pg := query.Search(ix, &query.Cache{Out: silent{}.CacheKey}, silent{}, query.Options{}, q, nil)
	report.Render(ix, newOutbox(), report.Options{}, q, pg)
}

// dsSuggest lists the terms of the primary index, and of the mirror, which holds only the ghost.
func dsSuggest() {
	ix := &index.Index{}
	ix.Open(muted{}, index.Options{})
	defer ix.Flush()
	load(ix)
	mx := &index.Index{}
	mx.Open(muted{}, index.Options{})
	defer mx.Flush()
	mx.Add(ghost())
	report.Suggest(ix, newOutbox(), "terms", 20)
	report.Suggest(mx, newReplica(), "terms", 20)
}

// dsSlow raises the alert of a slow query: the switch is on, and nothing else is run.
func dsSlow() {
	report.Slow(newOutbox(), report.Options{Alert: true}, session(request()))
}

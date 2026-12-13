package main

import "github.com/yagihash/rivus-bench/programs/go/docsearch/index"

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

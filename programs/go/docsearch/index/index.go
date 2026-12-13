// Package index is the inverted index of docsearch. A document is analysed into terms, and the terms go into the shard of the document as
// postings: the documents that have the term, and the positions in them. A shard has one dictionary for every field; the analyzers
// remember which terms they produced, so the snapshot has a section for each analyzer. The store keeps the documents. The caller defers
// Flush, which writes the snapshot.
package index

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/text"
)

// Out is where the index reports: the snapshot (a section for each dictionary and one for the stored documents), the audit file and the
// error text. The entry gives it the fake writes.
type Out interface {
	Terms(line string)
	Tags(line string)
	Names(line string)
	Docs(line string)
	Audit(line string)
	Err(text string)
}

// Options are the switches of an index; the scenarios leave both off.
type Options struct{ Verbose, Dump bool }

// Editor is the author that Update stamps on a document it has replaced.
const Editor = "editor"

type dict map[string][]model.Posting

// Index is a set of shards and the store of the documents; a document lives in the shard that its id picks.
type Index struct {
	opt               Options
	out               Out
	shards            []dict
	docs              map[int]model.Doc
	files             map[string]int
	next              int
	stem, lower, fold text.Analyzer
}

// Open makes the zero Index ready: it reports to out, and has two empty shards.
func (x *Index) Open(out Out, opt Options) {
	x.opt, x.out = opt, out
	x.docs, x.files = map[int]model.Doc{}, map[string]int{}
	x.stem = text.For("stem")
	x.lower = text.For("lower")
	x.fold = text.For("fold")
	for i := 0; i < 2; i++ {
		x.shards = append(x.shards, dict{})
	}
}

// post records that a term occurs in doc at pos: a new posting, or one more position of the last posting when it is of the same document.
func post(ps []model.Posting, doc, pos int) []model.Posting {
	if n := len(ps); n > 0 && ps[n-1].Doc == doc {
		ps[n-1].Pos = append(ps[n-1].Pos, pos)
		return ps
	}
	return append(ps, model.Posting{Doc: doc, Pos: []int{pos}})
}

// fill puts the terms of s, analysed by a, into dst.
func fill(dst dict, a text.Analyzer, doc int, s string) {
	var terms []text.Term = text.Analyze(a, s)
	for _, t := range terms {
		dst[t.Text] = post(dst[t.Text], doc, t.Pos)
	}
}

// put indexes the text of d into its shard, and keeps the document and its file name.
func (x *Index) put(d model.Doc) {
	s := x.shards[d.ID%len(x.shards)]
	fill(s, x.stem, d.ID, d.Title)
	fill(s, x.stem, d.ID, d.Body)
	fill(s, x.lower, d.ID, strings.Join(d.Tags, " "))
	fill(s, x.fold, d.ID, d.Author)
	x.docs[d.ID] = d
	x.files[d.File] = d.ID
}

func first(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return tags[0]
}

// Add indexes a document, gives it the next id and audits it.
func (x *Index) Add(d model.Doc) int {
	d.ID = x.next
	x.next++
	x.put(d)
	tag := first(d.Tags)
	x.out.Audit("add " + strconv.Itoa(d.ID) + " " + d.File + " #" + tag)
	if x.opt.Verbose {
		x.out.Audit("title " + d.Title)
	}
	if x.opt.Dump {
		x.out.Err("dump " + d.Body)
	}
	return d.ID
}

// Update replaces a document: the new text is indexed in place of the old one, and the author of the revision is the editor.
func (x *Index) Update(id int, d model.Doc) bool {
	if _, ok := x.docs[id]; !ok {
		x.out.Err("no such document " + strconv.Itoa(id))
		return false
	}
	x.drop(id)
	d.ID, d.Author = id, Editor
	x.put(d)
	x.out.Audit("update " + strconv.Itoa(id) + " " + d.File + " by " + d.Author)
	return true
}

// RemoveFile drops the document that was read from file. A file that no document came from is an error.
func (x *Index) RemoveFile(file string) bool {
	id, ok := x.files[file]
	if !ok {
		x.out.Err("no such file " + file)
		return false
	}
	x.out.Audit("remove " + strconv.Itoa(id) + " " + x.docs[id].File)
	x.drop(id)
	return true
}

// drop removes the postings, the stored document and the file entry of a document.
func (x *Index) drop(id int) {
	for _, s := range x.shards {
		strip(s, id)
	}
	delete(x.files, x.docs[id].File)
	delete(x.docs, id)
}

func strip(m dict, id int) {
	for _, t := range keys(m) {
		var keep []model.Posting
		for _, p := range m[t] {
			if p.Doc != id {
				keep = append(keep, p)
			}
		}
		if len(keep) == 0 {
			delete(m, t)
		} else {
			m[t] = keep
		}
	}
}

// keys lists the terms of a dictionary in order: no output of the index depends on the order of a map.
func keys(m dict) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// positions is a posting's positions as pos,pos,.
func positions(ps []int) string {
	s := ""
	for _, pos := range ps {
		s += strconv.Itoa(pos) + ","
	}
	return s
}

// line is the snapshot line of a term: the term, then each posting as doc:pos,pos,.
func line(t string, ps []model.Posting) string {
	for _, p := range ps {
		t += " " + strconv.Itoa(p.Doc) + ":" + positions(p.Pos)
	}
	return t
}

// vocab is the terms that an analyzer produced, once each and in order.
func vocab(a text.Analyzer) []string {
	vs := slices.Clone(a.Vocab())
	sort.Strings(vs)
	return slices.Compact(vs)
}

// dump writes the terms of an analyzer that the dictionary still has.
func dump(m dict, a text.Analyzer, w func(string)) {
	for _, t := range vocab(a) {
		if ps, ok := m[t]; ok {
			l := line(t, ps)
			w(l)
		}
	}
}

// Flush writes the snapshot: the terms of each analyzer, shard by shard, and then the stored documents by id. The caller defers it.
func (x *Index) Flush() {
	for _, s := range x.shards {
		dump(s, x.stem, x.out.Terms)
		dump(s, x.lower, x.out.Tags)
		dump(s, x.fold, x.out.Names)
	}
	var ids []int
	for id := range x.docs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		d := x.docs[id]
		x.out.Docs(strconv.Itoa(id) + " " + d.Title + " by " + d.Author)
	}
}

// Postings is the postings of a term, shard by shard and sorted by document.
func (x *Index) Postings(term string) []model.Posting {
	var out []model.Posting
	for _, s := range x.shards {
		out = append(out, s[term]...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Doc < out[j].Doc
	})
	return out
}

// Terms lists the terms that the analyzer of a field ("terms": Stem, "tags": Lower or "names": Fold) produced and that the index still
// has, once each and in order.
func (x *Index) Terms(field string) []string {
	a := x.stem
	switch field {
	case "tags":
		a = x.lower
	case "names":
		a = x.fold
	}
	var live []string
	for _, t := range vocab(a) {
		for _, s := range x.shards {
			if _, ok := s[t]; ok {
				live = append(live, t)
				break
			}
		}
	}
	return live
}

// Doc is the stored document with the id.
func (x *Index) Doc(id int) model.Doc {
	return x.docs[id]
}

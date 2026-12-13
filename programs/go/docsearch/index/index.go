// Package index is the inverted index of docsearch. A document is analysed into terms, and the terms go into the shard of the document as
// postings: the documents that have the term, and the positions in them. Each analyzer has its own dictionary, and the store keeps the
// documents. The caller defers Flush, which writes the snapshot.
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

// shard has a dictionary for each analyzer: the terms of title and body (Stem), the tags (Lower) and the author names (Fold).
type shard struct{ terms, tags, names dict }

// Index is a set of shards and the store of the documents; a document lives in the shard that its id picks.
type Index struct {
	opt               Options
	out               Out
	shards            []*shard
	docs              map[int]model.Doc
	files             map[string]int
	next              int
	stem, lower, fold text.Analyzer
}

func New(out Out, opt Options) *Index {
	x := &Index{opt: opt, out: out, docs: map[int]model.Doc{}, files: map[string]int{}}
	x.stem = text.For("stem")
	x.lower = text.For("lower")
	x.fold = text.For("fold")
	for i := 0; i < 2; i++ {
		x.shards = append(x.shards, &shard{dict{}, dict{}, dict{}})
	}
	return x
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
	fill(s.terms, x.stem, d.ID, d.Title)
	fill(s.terms, x.stem, d.ID, d.Body)
	fill(s.tags, x.lower, d.ID, strings.Join(d.Tags, " "))
	fill(s.names, x.fold, d.ID, d.Author)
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
		for _, m := range []dict{s.terms, s.tags, s.names} {
			strip(m, id)
		}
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

func dump(m dict, w func(string)) {
	for _, t := range keys(m) {
		l := line(t, m[t])
		w(l)
	}
}

// Flush writes the snapshot: the three dictionaries shard by shard, and then the stored documents by id. The caller defers it.
func (x *Index) Flush() {
	for _, s := range x.shards {
		dump(s.terms, x.out.Terms)
		dump(s.tags, x.out.Tags)
		dump(s.names, x.out.Names)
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

// Postings is the postings of a term in the dictionary of a field ("terms", "tags" or "names"), shard by shard and sorted by document.
func (x *Index) Postings(field, term string) []model.Posting {
	var out []model.Posting
	for _, s := range x.shards {
		out = append(out, s.pick(field)[term]...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Doc < out[j].Doc
	})
	return out
}

// pick is the dictionary of a field: "terms" (also for a name that is none of them), "tags" or "names".
func (s *shard) pick(field string) dict {
	switch field {
	case "tags":
		return s.tags
	case "names":
		return s.names
	}
	return s.terms
}

// Terms lists the terms of the dictionary of a field, once each and in order.
func (x *Index) Terms(field string) []string {
	var all []string
	for _, s := range x.shards {
		all = append(all, keys(s.pick(field))...)
	}
	sort.Strings(all)
	return slices.Compact(all)
}

// Doc is the stored document with the id.
func (x *Index) Doc(id int) model.Doc {
	return x.docs[id]
}

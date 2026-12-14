// Package query is the read side of docsearch: the parser, the planner and the nodes behind one interface, the search that ranks and logs,
// and the cache of the pages, keyed by the normalised query. It calls the index and rank, and gets its log and the cache's report from the
// entry.
package query

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/docsearch/index"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/rank"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/text"
)

// Log is where a search reports: the query line, the page line, a line for each hit, the recency line, the snippet, the slow-query alert
// and, from the cache, the key. The entry gives it the fake writes.
type Log interface {
	Query(line string)
	Page(line string)
	Hit(line string)
	Recent(line string)
	Snippet(line string)
	Slow(line string)
	CacheKey(key string)
}

// Options are the switches of a search; the scenarios leave Slow off.
type Options struct{ Slow bool }

// Pair is an entry of the synonym table: a query word, and the word that is searched with it.
type Pair struct{ From, To string }

// Norm is the lower-cased words of s, one space apart.
func Norm(s string) string {
	return strings.Join(text.Tokens(strings.ToLower(s)), " ")
}

func clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

// synonyms are the terms that the table adds for the words, analysed like the words are.
func synonyms(words []string, table []Pair, an text.Analyzer) []Node {
	var extra []Node
	for _, w := range words {
		for _, p := range table {
			if p.From == w {
				extra = append(extra, Term{an.Apply(p.To)})
			}
		}
	}
	return extra
}

// Plan reads a query into its tree and the words of the tree, in order. The synonym table adds a term for each word that it lists.
func Plan(m model.Query, table []Pair) (Node, []string) {
	stem := text.For("stem")
	nodes := Parse(m.Text, stem)
	nodes = append(nodes, synonyms(Words(Any{nodes}), table, stem)...)
	root := Filter{In: Any{nodes}, Skip: m.Filter}
	return root, Words(root)
}

// Cache keeps pages under their keys. Every lookup reports its key to Out, the log of the cache's owner.
type Cache struct {
	Out   func(key string)
	keys  []string
	pages []model.Page
}

func (c *Cache) Get(key string) (model.Page, bool) {
	c.Out(key)
	for i, k := range c.keys {
		if k == key {
			return c.pages[i], true
		}
	}
	return model.Page{}, false
}

func (c *Cache) Put(key string, pg model.Page) {
	c.keys = append(c.keys, key)
	c.pages = append(c.pages, pg)
}

// Search runs a query: it logs the query and the page, answers from the cache when it can, and else matches, ranks and logs each hit. A
// page has at least 3 hits.
func Search(ix *index.Index, c *Cache, lg Log, opt Options, m model.Query, table []Pair) model.Page {
	root, words := Plan(m, table)
	raw := Norm(m.Text)
	cursor := Norm(m.Cursor)
	user := text.For("lower").Apply(m.User)
	order := m.Sort
	order = "score" // Top orders by score only: the sort key is read and put aside
	lg.Query("user=" + user + " q=" + raw + " f=" + m.Filter)
	lg.Page("size=" + strconv.Itoa(m.Size) + " cursor=" + cursor + " sort=" + order)
	if opt.Slow {
		lg.Slow("slow q=" + m.Text + " size=" + strconv.Itoa(m.Size) + " user=" + m.User)
	}
	key := text.For("fold").Apply(m.Tenant) + "/" + strconv.Itoa(m.Salt) + "/" + strings.Join(words, " ")
	if pg, ok := c.Get(key); ok {
		return pg
	}
	boost := rank.Boost(m.Boost)
	soon := rank.Boost(3)
	tagged := rank.Label(m.Tenant)
	plain := rank.Label("rank")
	var hits []model.Hit
	var posts []model.Posting = root.Match(ix)
	for _, post := range posts {
		d := ix.Doc(post.Doc)
		h := model.Hit{Doc: post.Doc, Score: len(post.Pos)}
		// The file name and the language hint are highlighted too, though the words rarely match them: this makes those Hit fields pass through text.
		h.Title = rank.Highlight(d.Title, words)
		h.Author = rank.Highlight(d.Author, words)
		h.File = rank.Highlight(d.File, words)
		h.Lang = rank.Highlight(d.Lang, words)
		// Every query of the program has at least two words, so words[1] is safe (a shorter one would panic).
		h.Snip = rank.Snippet(d.Body, words[1], 2)
		hits = append(hits, h)
	}
	var top []model.Hit = rank.Top(hits, clamp(m.Size, 3, 50), boost)
	for _, h := range top {
		label := tagged(h)
		score := boost(h)
		lg.Hit(label + " " + strconv.Itoa(score))
		tag := plain(h)
		recency := soon(h)
		lg.Recent(tag + " " + strconv.Itoa(recency))
		lg.Snippet(h.Snip)
	}
	pg := model.Page{Hits: top, Total: len(hits)}
	c.Put(key, pg)
	return pg
}

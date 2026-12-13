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

// Plan is what a query is run as: the tree, its words, the lines the log shows, the cache key and the scorers.
type Plan struct {
	Root                    Node
	Words                   []string
	Raw, User, Cursor, Sort string
	Key                     string
	K                       int
	Primary, Recency        rank.Scorer
	Sorted, Plain           func(h model.Hit) string
}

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

// Build plans a query. A page has at least 3 hits.
func Build(m model.Query, table []Pair) Plan {
	stem := text.For("stem")
	lower := text.For("lower")
	fold := text.For("fold")
	nodes := Parse(m.Text, stem)
	nodes = append(nodes, synonyms(Words(Any{nodes}), table, stem)...)
	root := Filter{In: Any{nodes}, Skip: m.Filter}
	words := Words(root)
	weight := rank.Weight(2)
	boost := rank.Boost(m.Boost)
	soon := rank.Boost(3)
	m.Sort = "score" // Top orders by score only: the sort key is read and put aside
	return Plan{
		Root:    root,
		Words:   words,
		Raw:     Norm(m.Text),
		User:    lower.Apply(m.User),
		Cursor:  Norm(m.Cursor),
		Sort:    m.Sort,
		Key:     fold.Apply(m.Tenant) + "/" + strconv.Itoa(m.Salt) + "/" + strings.Join(words, " "),
		K:       clamp(m.Size, 3, 50),
		Primary: rank.Chain(weight, boost),
		Recency: rank.Chain(weight, soon),
		Sorted:  rank.Label(m.Tenant),
		Plain:   rank.Label("rank"),
	}
}

// Cache keeps pages under their keys. Every lookup reports its key to out, the log of the cache's owner.
type Cache struct {
	out   func(key string)
	keys  []string
	pages []model.Page
}

func NewCache(out func(key string)) *Cache {
	return &Cache{out: out}
}

func (c *Cache) Get(key string) (model.Page, bool) {
	c.out(key)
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

// Search runs a query: it logs the query and the page, answers from the cache when it can, and else matches, ranks and logs each hit.
func Search(ix *index.Index, c *Cache, lg Log, opt Options, m model.Query, table []Pair) model.Page {
	p := Build(m, table)
	lg.Query("user=" + p.User + " q=" + p.Raw + " f=" + m.Filter)
	lg.Page("size=" + strconv.Itoa(m.Size) + " cursor=" + p.Cursor + " sort=" + p.Sort)
	if opt.Slow {
		lg.Slow("slow q=" + m.Text + " size=" + strconv.Itoa(m.Size) + " user=" + m.User)
	}
	if pg, ok := c.Get(p.Key); ok {
		return pg
	}
	var hits []model.Hit
	var posts []model.Posting = p.Root.Match(ix)
	for _, post := range posts {
		hits = append(hits, model.Hit{Doc: post.Doc, Score: len(post.Pos), Title: ix.Doc(post.Doc).Title})
	}
	var top []model.Hit = rank.Top(hits, p.K, p.Primary)
	for _, h := range top {
		label := p.Sorted(h)
		score := p.Primary(h)
		lg.Hit(label + " " + strconv.Itoa(score))
		plain := p.Plain(h)
		recency := p.Recency(h)
		lg.Recent(plain + " " + strconv.Itoa(recency))
		body := ix.Doc(h.Doc).Body
		snip := rank.Snippet(body, p.Words[0], 2)
		lg.Snippet(snip)
	}
	pg := model.Page{Hits: top, Total: len(hits)}
	c.Put(p.Key, pg)
	return pg
}

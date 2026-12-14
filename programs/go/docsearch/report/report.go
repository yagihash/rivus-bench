// Package report renders what a search ends in: the page for the client, the export of its documents, the metric, the audit line, the
// error text of a miss, the list of suggestions and the alert of a slow query. It reads the documents from the index and scores the hits
// with rank (it does not call query), and writes to the Out that the entry gives it.
package report

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/docsearch/index"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/rank"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/text"
)

// Out is where a report goes: the page and the suggestions (network), the export and the audit line (files), the metric (database), the
// error text and the alert (network). The entry gives it the fake writes.
type Out interface {
	Page(body string)
	Export(line string)
	Metric(line string)
	Audit(line string)
	Err(text string)
	Suggest(list string)
	Alert(line string)
}

// Options are the switches of a report; the scenarios leave Trace off, and only the slow-query scenario turns Alert on.
type Options struct{ Alert, Trace bool }

// Words is the lower-cased words of s, one space apart.
func Words(s string) string {
	var ws []string
	var terms []text.Term = text.Analyze(text.For("lower"), s)
	for _, t := range terms {
		ws = append(ws, t.Text)
	}
	return strings.Join(ws, " ")
}

// Render reports the page of a query: the page and the export of its hits, the metric and the audit line; a page without hits is the
// error text. The sort key and the cursor that the client sent are put aside: the page lists by score, and its next cursor is its length.
func Render(ix *index.Index, out Out, opt Options, q model.Query, pg model.Page) {
	if len(pg.Hits) == 0 {
		out.Err("no hits for " + Words(q.Text))
		return
	}
	by := rank.Boost(q.Boost)
	flat := rank.Boost(0)
	named := rank.Label(q.User)
	plain := rank.Label("hit")
	heavy := rank.Weight(q.Size)
	unit := rank.Weight(1)
	order, next, salt, filter := q.Sort, q.Cursor, q.Salt, q.Filter
	// The control row of the overwritten sort key (order, shown in the page line) depends on this assignment: do not remove it.
	order = "score"
	next = strconv.Itoa(len(pg.Hits))
	salt = pg.Total
	filter = "*"
	head := Words("Search Results")
	var rows []string
	var hits []model.Hit = pg.Hits
	for i, h := range hits {
		label := plain(h)
		score := by(h)
		rows = append(rows, strconv.Itoa(i+1)+". "+label+" "+strconv.Itoa(score)+" by "+h.Author+": "+h.Snip+" ("+h.File+" "+h.Lang+")")
		d := ix.Doc(h.Doc)
		weight := heavy(h)
		out.Export(strconv.Itoa(d.ID) + " " + h.Title + " " + h.File + " " + h.Lang + " #" + d.Tags[0] + " " + strconv.Itoa(weight))
	}
	out.Page(head + ": " + strings.Join(rows, "; ") + " order=" + order + " next=" + next)
	first := pg.Hits[0]
	base := flat(first)
	extra := unit(first)
	out.Metric("tenant=" + q.Tenant + " hits=" + strconv.Itoa(pg.Total) + " score=" + strconv.Itoa(base) + " unit=" + strconv.Itoa(extra) + " salt=" + strconv.Itoa(salt))
	who := named(first)
	words := Words(q.Text)
	// Ids are given in load order (article 0, manual 1), so doc 1 is the manual.
	file := ix.Doc(1).File
	out.Audit(who + " q=" + words + " filter=" + filter + " score=" + strconv.Itoa(base) + " file=" + file)
	if opt.Trace {
		out.Audit("trace tenant=" + q.Tenant)
	}
}

// Suggest lists the terms of a dictionary of the index ("terms", "tags" or "names"), at most n of them, for the box that completes a query.
func Suggest(ix *index.Index, out Out, field string, n int) {
	var terms []string = ix.Terms(field)
	if len(terms) > n {
		terms = terms[:n]
	}
	out.Suggest(strings.Join(terms, ","))
}

// Slow raises the alert of a slow query, when the switch is on.
func Slow(out Out, opt Options, q model.Query) {
	if opt.Alert {
		out.Alert("slow q=" + Words(q.Text))
	}
}

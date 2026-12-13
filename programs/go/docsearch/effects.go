package main

import "github.com/yagihash/rivus-bench/programs/go/docsearch/fakes"

// nopOut, nopLog and nopBox keep nothing: the outs below embed the one of their interface and write only the lines they keep.
type nopOut struct{}

func (nopOut) Terms(line string) {
}
func (nopOut) Tags(line string) {
}
func (nopOut) Names(line string) {
}
func (nopOut) Docs(line string) {
}
func (nopOut) Audit(line string) {
}
func (nopOut) Err(text string) {
}

type nopLog struct{}

func (nopLog) Query(line string) {
}
func (nopLog) Page(line string) {
}
func (nopLog) Hit(line string) {
}
func (nopLog) Recent(line string) {
}
func (nopLog) Snippet(line string) {
}
func (nopLog) Slow(line string) {
}
func (nopLog) CacheKey(key string) {
}

type nopBox struct{}

func (nopBox) Page(body string) {
}
func (nopBox) Export(line string) {
}
func (nopBox) Metric(line string) {
}
func (nopBox) Audit(line string) {
}
func (nopBox) Err(text string) {
}
func (nopBox) Suggest(list string) {
}
func (nopBox) Alert(line string) {
}

// effects are the fake writes of the primary index: the snapshot, the audit file and the error log.
type effects struct{ fs *fakes.FS }

func newEffects() *effects {
	return &effects{fs: &fakes.FS{}}
}

func (e *effects) Terms(line string) {
	e.fs.Append("snapshot", line)
	sinkString("k-terms", line)
}

func (e *effects) Tags(line string) {
	e.fs.Append("snapshot", line)
	sinkString("k-tags", line)
}

func (e *effects) Names(line string) {
	e.fs.Append("snapshot", line)
	sinkString("k-names", line)
}

func (e *effects) Docs(line string) {
	e.fs.Append("snapshot", line)
	sinkString("k-docs", line)
}

func (e *effects) Audit(line string) {
	e.fs.Append("audit", line)
	sinkString("k-audit", line)
}

func (e *effects) Err(text string) {
	e.fs.Append("errors", text)
	sinkString("k-err", text)
}

// mirror is the replica's out: one snapshot file for every section, and nothing else.
type mirror struct {
	nopOut
	fs *fakes.FS
}

func newMirror() *mirror {
	return &mirror{fs: &fakes.FS{}}
}

func (m *mirror) write(line string) {
	m.fs.Append("mirror", line)
	sinkString("k-mirror", line)
}

func (m *mirror) Terms(line string) {
	m.write(line)
}

func (m *mirror) Tags(line string) {
	m.write(line)
}

func (m *mirror) Names(line string) {
	m.write(line)
}

func (m *mirror) Docs(line string) {
	m.write(line)
}

// muted is the out of the index in the search scenarios: nothing of the snapshot is kept.
type muted struct{ nopOut }

// qlog is the query log of the primary tenant: one file, and a sink for each kind of line.
type qlog struct{ fs *fakes.FS }

func newQlog() *qlog {
	return &qlog{fs: &fakes.FS{}}
}

func (l *qlog) Query(line string) {
	l.fs.Append("query", line)
	sinkString("k-qlog", line)
}

func (l *qlog) Page(line string) {
	l.fs.Append("query", line)
	sinkString("k-qpage", line)
}

func (l *qlog) Hit(line string) {
	l.fs.Append("query", line)
	sinkString("k-qhits", line)
}

func (l *qlog) Recent(line string) {
	l.fs.Append("query", line)
	sinkString("k-qrec", line)
}

func (l *qlog) Snippet(line string) {
	l.fs.Append("query", line)
	sinkString("k-qsnip", line)
}

func (l *qlog) Slow(line string) {
	l.fs.Append("alerts", line)
	sinkString("k-qslow", line)
}

func (l *qlog) CacheKey(key string) {
	l.fs.Append("cache", key)
	sinkString("k-ckey", key)
}

// quiet is the log of the second tenant: it keeps its query lines and cache keys, and nothing else.
type quiet struct {
	nopLog
	fs *fakes.FS
}

func newQuiet() *quiet {
	return &quiet{fs: &fakes.FS{}}
}

func (l *quiet) Query(line string) {
	l.fs.Append("query2", line)
	sinkString("k-qlog2", line)
}

func (l *quiet) CacheKey(key string) {
	l.fs.Append("cache2", key)
	sinkString("k-ckey2", key)
}

// silent is the query log of the report scenarios: the search that they run keeps no line.
type silent struct{ nopLog }

// outbox is the fake writes of the report of the primary tenant: the page, the suggestions and the alert go over the network, the export
// and the audit line into files, and the metric into the database.
type outbox struct {
	conn *fakes.Conn
	fs   *fakes.FS
	db   *fakes.DB
}

func newOutbox() *outbox {
	return &outbox{conn: &fakes.Conn{}, fs: &fakes.FS{}, db: &fakes.DB{}}
}

func (o *outbox) Page(body string) {
	o.conn.Write(fakes.Frame{Kind: 1, Text: body})
	sinkString("k-rpage", body)
}

func (o *outbox) Export(line string) {
	o.fs.Append("export", line)
	sinkString("k-rexport", line)
}

func (o *outbox) Metric(line string) {
	o.db.Insert(fakes.Row{Name: line})
	sinkString("k-rmetric", line)
}

func (o *outbox) Audit(line string) {
	o.fs.Append("report-audit", line)
	sinkString("k-raudit", line)
}

func (o *outbox) Err(text string) {
	o.fs.Append("report-errors", text)
	sinkString("k-rerr", text)
}

func (o *outbox) Suggest(list string) {
	o.conn.Write(fakes.Frame{Kind: 2, Text: list})
	sinkString("k-rsuggest", list)
}

func (o *outbox) Alert(line string) {
	o.conn.Write(fakes.Frame{Kind: 3, Text: line})
	sinkString("k-ralert", line)
}

// sidebox is the report out of the second tenant: it keeps its metric and its audit line, and nothing else.
type sidebox struct {
	nopBox
	fs *fakes.FS
	db *fakes.DB
}

func newSidebox() *sidebox {
	return &sidebox{fs: &fakes.FS{}, db: &fakes.DB{}}
}

func (s *sidebox) Metric(line string) {
	s.db.Insert(fakes.Row{Name: line})
	sinkString("k-rmetric2", line)
}

func (s *sidebox) Audit(line string) {
	s.fs.Append("report-audit2", line)
	sinkString("k-raudit2", line)
}

// replica is the report out of the mirror: it keeps the suggestion list, and nothing else.
type replica struct {
	nopBox
	conn *fakes.Conn
}

func newReplica() *replica {
	return &replica{conn: &fakes.Conn{}}
}

func (r *replica) Suggest(list string) {
	r.conn.Write(fakes.Frame{Kind: 2, Text: list})
	sinkString("k-rsuggest2", list)
}

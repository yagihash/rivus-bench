package main

import "github.com/yagihash/rivus-bench/programs/go/docsearch/fakes"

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
type mirror struct{ fs *fakes.FS }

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

func (m *mirror) Audit(line string) {
}

func (m *mirror) Err(text string) {
}

// muted is the out of the index in the search scenarios: nothing of the snapshot is kept.
type muted struct{}

func (muted) Terms(line string) {
}

func (muted) Tags(line string) {
}

func (muted) Names(line string) {
}

func (muted) Docs(line string) {
}

func (muted) Audit(line string) {
}

func (muted) Err(text string) {
}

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
type quiet struct{ fs *fakes.FS }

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

func (l *quiet) Page(line string) {
}

func (l *quiet) Hit(line string) {
}

func (l *quiet) Recent(line string) {
}

func (l *quiet) Snippet(line string) {
}

func (l *quiet) Slow(line string) {
}

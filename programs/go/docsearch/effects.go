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

package main

import "github.com/yagihash/rivus-bench/programs/go/memfs/fakes"

// nopOut keeps nothing: the outs below embed it and write only the lines they keep.
type nopOut struct{}

func (nopOut) Ls(page string) {
}
func (nopOut) Export(line string) {
}
func (nopOut) Stat(line string) {
}
func (nopOut) Close(line string) {
}
func (nopOut) Du(line string) {
}
func (nopOut) Snap(line string) {
}
func (nopOut) Mounts(line string) {
}
func (nopOut) Journal(line string) {
}

// effects are the fake writes of the file system: the listing goes over the network, the export and the close line into files, and the
// stat line into the database.
type effects struct {
	conn *fakes.Conn
	fs   *fakes.FS
	db   *fakes.DB
}

func newEffects() *effects {
	return &effects{conn: &fakes.Conn{}, fs: &fakes.FS{}, db: &fakes.DB{}}
}

func (e *effects) Ls(page string) {
	e.conn.Write(fakes.Frame{Kind: 1, Text: page})
	sinkString("k-ls", page)
}

func (e *effects) Export(line string) {
	e.fs.Append("export", line)
	sinkString("k-export", line)
}

func (e *effects) Stat(line string) {
	e.db.Insert(fakes.Row{Name: line})
	sinkString("k-stat", line)
}

func (e *effects) Close(line string) {
	e.fs.Append("close", line)
	sinkString("k-close", line)
}

func (e *effects) Du(line string) {
	e.db.Insert(fakes.Row{Name: line})
	sinkString("k-du", line)
}

func (e *effects) Snap(line string) {
	e.fs.Append("snap", line)
	sinkString("k-snap", line)
}

func (e *effects) Mounts(line string) {
	e.conn.Write(fakes.Frame{Kind: 2, Text: line})
	sinkString("k-mounts", line)
}

func (e *effects) Journal(line string) {
	e.fs.Append("journal", line)
	sinkString("k-journal", line)
}

// scratch is the out of the scratch copy: it keeps its export, and nothing else.
type scratch struct {
	nopOut
	fs *fakes.FS
}

func newScratch() *scratch {
	return &scratch{fs: &fakes.FS{}}
}

func (s *scratch) Export(line string) {
	s.fs.Append("scratch", line)
	sinkString("k-scratch", line)
}

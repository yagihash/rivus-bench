package main

import (
	"github.com/yagihash/rivus-bench/programs/go/repo/fakes"
	"github.com/yagihash/rivus-bench/programs/go/repo/repo"
)

type table struct {
	db   *fakes.DB
	rows []repo.Row
}

func (t *table) Put(key, data string) {
	t.db.Insert(fakes.Row{Key: len(t.rows), Name: key, Note: data})
	sinkString("k-row", key+"|"+data)
	for i := range t.rows {
		if t.rows[i].Key == key {
			t.rows[i].Data = data
			return
		}
	}
	t.rows = append(t.rows, repo.Row{Key: key, Data: data})
}

func (t *table) Rows() []repo.Row {
	return t.rows
}

type effects struct {
	net *fakes.Conn
	fs  *fakes.FS
}

func (e *effects) Publish(key, data string) {
	e.net.Write(fakes.Frame{Kind: 1, Text: key + " " + data})
	sinkString("k-pub", key+" "+data)
}

func (e *effects) Audit(line string) {
	e.fs.Append("audit", line)
	sinkString("k-audit", line)
}

func (e *effects) CacheKey(key string) {
	sinkString("k-ckey", key)
}

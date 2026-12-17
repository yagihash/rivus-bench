package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/cfgreader/fakes"
	"github.com/yagihash/rivus-bench/programs/go/cfgreader/xform"
)

// emit writes the configuration: the host and the port to the connection, the name and the ttl to a file.
func emit(fs *fakes.FS, out *fakes.Conn, cfg xform.Config) {
	out.Write(fakes.Frame{Kind: 1, Text: cfg.Host})
	sinkString("k-host", cfg.Host)
	out.Write(fakes.Frame{Kind: 2, N: cfg.Port})
	sink("k-port", cfg.Port)
	fs.WriteFile("out.conf", "name = "+cfg.Name+"\nttl = "+strconv.Itoa(cfg.TTL)+"\n")
	sinkString("k-name", cfg.Name)
	sink("k-ttl", cfg.TTL)
	sinkString("k-mode", cfg.Mode)
}

// report appends the reason a file was refused to the error log.
func report(fs *fakes.FS, err error) {
	fs.Append("error.log", err.Error())
	sinkString("k-err", err.Error())
}

// emitItems writes the value of two items to the connection and the note of the first to a file.
func emitItems(fs *fakes.FS, out *fakes.Conn, a, b xform.Item) {
	out.Write(fakes.Frame{Kind: 3, Text: a.Val})
	sinkString("k-ia", a.Val)
	out.Write(fakes.Frame{Kind: 4, Text: b.Val})
	sinkString("k-ib", b.Val)
	fs.WriteFile("items.conf", a.Note)
	sinkString("k-ianote", a.Note)
}

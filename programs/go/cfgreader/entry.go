package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/cfgreader/conf"
	"github.com/yagihash/rivus-bench/programs/go/cfgreader/fakes"
	"github.com/yagihash/rivus-bench/programs/go/cfgreader/xform"
)

// defaults is the configuration of a key that no file sets; the default name is given by the caller.
func defaults() xform.Config {
	return xform.Config{Host: "localhost", Port: 80, TTL: 30, Mode: "std", Name: sourceString("c-def")}
}

// load reads one file, lexes and parses it, and applies its entries to cfg.
func load(fs *fakes.FS, path string, cfg *xform.Config) error {
	text := fs.ReadAll(path)
	toks := conf.Lex(text)
	es, err := conf.Parse(toks)
	if err != nil {
		return err
	}
	xform.Apply(cfg, es)
	return nil
}

// configure loads app.conf onto the defaults and, if there is an over.conf, merges it over the result.
func configure(fs *fakes.FS) (xform.Config, error) {
	cfg := defaults()
	if err := load(fs, "app.conf", &cfg); err != nil {
		return cfg, err
	}
	if fs.Open("over.conf") {
		var over xform.Config
		if err := load(fs, "over.conf", &over); err != nil {
			return cfg, err
		}
		xform.Merge(&cfg, over)
	}
	return cfg, nil
}

// run is the entry of a scenario: configure, then write the result out, or the reason it failed.
func run(fs *fakes.FS) {
	cfg, err := configure(fs)
	if err != nil {
		report(fs, err)
		return
	}
	emit(fs, &fakes.Conn{}, cfg)
}

// keyLine is the line of a key in a file, with the value of the key's source. hostname is the old name of host; oport and bad are lines for the port.
func keyLine(key string) string {
	switch key {
	case "name":
		return "name = " + sourceString("c-name") + "\n"
	case "host", "hostname":
		return key + " = " + sourceString("c-host") + "\n"
	case "port":
		return "port = " + strconv.Itoa(source("c-port")) + "\n"
	case "ttl":
		return "ttl = " + strconv.Itoa(source("c-ttl")) + "\n"
	case "mode":
		return "mode = " + sourceString("c-mode") + "\n"
	case "oport":
		return "port = " + strconv.Itoa(source("c-oport")) + "\n"
	case "bad":
		return "port = " + sourceString("c-bad") + "\n"
	}
	return ""
}

// file is a file with a comment and the lines of the keys.
func file(keys ...string) string {
	text := "# main\n"
	for _, k := range keys {
		text += keyLine(k)
	}
	return text
}

// cfgOk reads one file with every key; cfgMerge adds a second file that sets the port; cfgDef reads a file that has an old name for
// the host and no name; cfgBad reads a file whose port is not a number.
func cfgOk() {
	fs := &fakes.FS{}
	fs.WriteFile("app.conf", file("name", "host", "port", "ttl", "mode"))
	run(fs)
}

func cfgMerge() {
	fs := &fakes.FS{}
	fs.WriteFile("app.conf", file("name", "host", "port", "ttl", "mode"))
	fs.WriteFile("over.conf", file("oport"))
	run(fs)
}

func cfgDef() {
	fs := &fakes.FS{}
	fs.WriteFile("app.conf", file("hostname", "port"))
	run(fs)
}

func cfgBad() {
	fs := &fakes.FS{}
	fs.WriteFile("app.conf", file("host", "bad"))
	run(fs)
}

// cfgItems puts two items into two tables, overlays one on the other and reads both back by key.
func cfgItems() {
	fs := &fakes.FS{}
	base := xform.Items{}
	base["a"] = xform.Item{Val: sourceString("c-ia"), Note: "n"}
	top := xform.Items{}
	top["b"] = xform.Item{Val: sourceString("c-ib"), Note: "n"}
	all := xform.Overlay(base, top)
	a := xform.Find(all, "a")
	b := xform.Find(all, "b")
	emitItems(fs, &fakes.Conn{}, a, b)
}

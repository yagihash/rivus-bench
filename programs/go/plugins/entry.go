package main

import (
	"github.com/yagihash/rivus-bench/programs/go/plugins/plug"
	"github.com/yagihash/rivus-bench/programs/go/plugins/reg"
)

// setup registers the three kinds of plugin, each with the factory that builds it from a configuration, and the default that an
// unknown name gets.
func setup(e *effects) *reg.Registry {
	r := &reg.Registry{}
	r.Register("file", func(c reg.Cfg) reg.Plugin {
		return reg.Bind(plug.NewFile(e, c))
	})
	r.Register("net", func(c reg.Cfg) reg.Plugin {
		return reg.Bind(plug.NewNet(e, c))
	})
	r.Register("db", func(c reg.Cfg) reg.Plugin {
		return reg.Bind(&plug.DB{Out: e})
	})
	r.Default = func(c reg.Cfg) reg.Plugin {
		return plug.NewFile(e, reg.Cfg{Path: "default.log"})
	}
	return r
}

// open builds the plugin of a name and wraps it in the logging decorator, which tags its lines with the name.
func open(e *effects, r *reg.Registry, name string, c reg.Cfg) reg.Plugin {
	p := r.Open(name, c)
	l := &plug.Logged{Next: p, Out: e}
	l.Tag = name
	return l
}

func cfg() reg.Cfg {
	return reg.Cfg{Path: sourceString("s-path"), Addr: sourceString("s-addr")}
}

func payload() reg.Msg {
	return reg.Msg{Text: sourceString("s-data"), N: source("s-n")}
}

// send gives a message to a plugin.
func send(p reg.Plugin, m reg.Msg) {
	p.Send(m)
}

// plugFile opens the file plugin with the configuration, and the db plugin, and sends the payload to both.
func plugFile() {
	e := newEffects()
	r := setup(e)
	send(open(e, r, "file", cfg()), payload())
	send(open(e, r, "db", reg.Cfg{}), payload())
}

// plugTwo builds two file plugins, only the second of which is sent to, and a net plugin that gets the configuration.
func plugTwo() {
	e := newEffects()
	r := setup(e)
	open(e, r, "file", cfg())
	send(open(e, r, "file", reg.Cfg{Path: "out.txt"}), payload())
	send(open(e, r, "net", cfg()), payload())
}

// plugDefault opens a name that nobody registered, so the default plugin is used, and stamps it; the net and db plugins get the payload.
func plugDefault() {
	e := newEffects()
	r := setup(e)
	u := open(e, r, sourceString("s-name"), reg.Cfg{})
	send(&plug.Stamp{Next: u, Text: "hidden"}, payload())
	send(open(e, r, "net", reg.Cfg{Addr: "10.0.0.9"}), payload())
	send(open(e, r, "db", reg.Cfg{}), payload())
}

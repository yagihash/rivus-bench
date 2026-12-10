package plug

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/plugins/reg"
)

// Out is where the plugins put what they send: the entry gives it the fake writes.
type Out interface {
	File(path, text string)
	Net(addr, text string)
	DB(n int, text string)
	Log(line string)
}

// File writes the text of a message to a path.
type File struct {
	Out  Out
	Path string
}

// NewFile builds a file plugin from the path of the configuration.
func NewFile(out Out, c reg.Cfg) *File {
	f := &File{Out: out}
	f.Path = c.Path
	return f
}

// Send writes the text.
func (f *File) Send(m reg.Msg) {
	p := f.Path
	f.Out.File(p, m.Text)
}

// Net sends the text of a message to an address.
type Net struct {
	Out  Out
	Addr string
}

// NewNet builds a net plugin from the address of the configuration.
func NewNet(out Out, c reg.Cfg) *Net {
	n := &Net{Out: out}
	n.Addr = c.Addr
	return n
}

// Send sends the text.
func (n *Net) Send(m reg.Msg) {
	a := n.Addr
	n.Out.Net(a, m.Text)
}

// DB stores the number of a message.
type DB struct {
	Out Out
}

// Send stores the number.
func (d *DB) Send(m reg.Msg) {
	d.Out.DB(m.N, m.Text)
}

// Logged is a decorator: it logs each message, text and number, with its tag, and passes it on.
type Logged struct {
	Next reg.Plugin
	Out  Out
	Tag  string
}

// Send logs the message and gives it to the next plugin.
func (l *Logged) Send(m reg.Msg) {
	t := l.Tag
	l.Out.Log(t + ":" + m.Text + "/" + strconv.Itoa(m.N))
	l.Next.Send(m)
}

// Stamp is a decorator that replaces the text of a message by its own.
type Stamp struct {
	Next reg.Plugin
	Text string
}

// Send replaces the text and passes the message on.
func (s *Stamp) Send(m reg.Msg) {
	m.Text = s.Text
	s.Next.Send(m)
}

package main

import (
	"github.com/yagihash/rivus-bench/programs/go/sheet/book"
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/fakes"
	"github.com/yagihash/rivus-bench/programs/go/sheet/view"
)

// session is one user's work on a sheet: the sheet, the screen it is drawn on, the files and the database.
type session struct {
	book *book.Book
	conn *fakes.Conn
	fs   *fakes.FS
	db   *fakes.DB
}

func newSession() *session {
	return &session{book: book.New(), conn: &fakes.Conn{}, fs: &fakes.FS{}, db: &fakes.DB{}}
}

// enter types into a cell and shows the reason when the sheet refuses it.
func (s *session) enter(name, input string) {
	if err := s.book.Set(name, input); err != nil {
		s.fail(err.Error())
	}
}

func (s *session) fail(text string) {
	s.conn.Write(fakes.Frame{Kind: 9, Text: text})
	sinkString("k-error", text)
}

func (s *session) draw(area cell.Range) {
	page := view.Grid(s.book, area)
	s.conn.Write(fakes.Frame{Kind: 1, Text: page})
	sinkString("k-grid", page)
}

func (s *session) status(at cell.Ref) {
	line := view.Line(s.book, at)
	s.conn.Write(fakes.Frame{Kind: 2, Text: line})
	sinkString("k-status", line)
}

func (s *session) export(path string, area cell.Range) {
	text := view.CSV(s.book, area)
	s.fs.WriteFile(path, text)
	sinkString("k-export", text)
}

func (s *session) journal() {
	text := view.History(s.book.Changes())
	s.fs.Append("changes.log", text)
	sinkString("k-log", text)
}

// save stores one row for each cell of the area that shows something.
func (s *session) save(area cell.Range) {
	refs := area.Refs()
	for i := 0; i < len(refs); i++ {
		r := refs[i]
		v := s.book.At(r).String()
		if v == "" {
			continue
		}
		s.db.Insert(fakes.Row{Key: i, Name: r.Name(), Note: v})
		sinkString("k-row", r.Name()+"="+v)
	}
}

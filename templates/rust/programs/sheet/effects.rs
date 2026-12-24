// effects: one user's work on a sheet, and the fake writes of what it shows.
use crate::book::Book;
use crate::calc::Cells;
use crate::cell::{Range, Ref};
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::view;

/// Session holds the sheet, the screen it is drawn on, the files and the database.
pub struct Session {
    book: Book,
    conn: Conn,
    fs: Fs,
    db: Db,
}

impl Session {
    pub fn new() -> Session {
        {{probe}}
        Session { book: Book::new(), conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }

    /// enter types into a cell and shows the reason when the sheet refuses it.
    pub fn enter(&mut self, name: &str, input: &str) {
        {{probe}}
        if let Err(reason) = self.book.{{layer "sset"}}set(name, input) {
            self.{{layer "serr"}}fail(&reason);
        }
    }

    pub fn clear(&mut self, at: Ref) {
        {{probe}}
        self.book.clear(at);
    }

    fn fail(&mut self, text: &str) {
        {{probe}}
        self.conn.write(Frame { kind: 9, n: 0, text: text.to_string() });
        {{sink "k-error"}}sink_string_at("k-error", text);
    }

    pub fn draw(&mut self, area: Range) {
        {{probe}}
        let page = {{layer "sgrid"}}view::grid(&self.book, area);
        self.conn.write(Frame { kind: 1, n: 0, text: page.clone() });
        {{sink "k-grid"}}sink_string_at("k-grid", &page);
    }

    pub fn status(&mut self, at: Ref) {
        {{probe}}
        let line = {{layer "sline"}}view::line(&self.book, at);
        self.conn.write(Frame { kind: 2, n: 0, text: line.clone() });
        {{sink "k-status"}}sink_string_at("k-status", &line);
    }

    pub fn export(&mut self, path: &str, area: Range) {
        {{probe}}
        let text = {{layer "scsv"}}view::csv(&self.book, area);
        self.fs.write_file(path, &text);
        {{sink "k-export"}}sink_string_at("k-export", &text);
    }

    pub fn journal(&mut self) {
        {{probe}}
        let text = {{layer "shist"}}view::history(self.book.changes());
        self.fs.append("changes.log", &text);
        {{sink "k-log"}}sink_string_at("k-log", &text);
    }

    /// save stores one row for each cell of the area that shows something.
    pub fn save(&mut self, area: Range) {
        {{probe}}
        for (key, r) in (0..).zip(area.refs()) {
            let shown = self.book.{{layer "sat"}}at(r).show();
            if shown.is_empty() {
                continue;
            }
            let line = format!("{}={}", r.name(), shown);
            self.db.insert(Row { key, name: r.name(), qty: 0, note: shown });
            {{sink "k-row"}}sink_string_at("k-row", &line);
        }
    }
}

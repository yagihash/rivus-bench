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
        
        Session { book: Book::new(), conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }

    /// enter types into a cell and shows the reason when the sheet refuses it.
    pub fn enter(&mut self, name: &str, input: &str) {
        
        if let Err(reason) = self.book.set(name, input) {
            self.fail(&reason);
        }
    }

    pub fn clear(&mut self, at: Ref) {
        
        self.book.clear(at);
    }

    fn fail(&mut self, text: &str) {
        
        self.conn.write(Frame { kind: 9, n: 0, text: text.to_string() });
        sink_string_at("k-error", text);
    }

    pub fn draw(&mut self, area: Range) {
        
        let page = view::grid(&self.book, area);
        self.conn.write(Frame { kind: 1, n: 0, text: page.clone() });
        sink_string_at("k-grid", &page);
    }

    pub fn status(&mut self, at: Ref) {
        
        let line = view::line(&self.book, at);
        self.conn.write(Frame { kind: 2, n: 0, text: line.clone() });
        sink_string_at("k-status", &line);
    }

    pub fn export(&mut self, path: &str, area: Range) {
        
        let text = view::csv(&self.book, area);
        self.fs.write_file(path, &text);
        sink_string_at("k-export", &text);
    }

    pub fn journal(&mut self) {
        
        let text = view::history(self.book.changes());
        self.fs.append("changes.log", &text);
        sink_string_at("k-log", &text);
    }

    /// save stores one row for each cell of the area that shows something.
    pub fn save(&mut self, area: Range) {
        
        for (key, r) in (0..).zip(area.refs()) {
            let shown = self.book.at(r).show();
            if shown.is_empty() {
                continue;
            }
            let line = format!("{}={}", r.name(), shown);
            self.db.insert(Row { key, name: r.name(), qty: 0, note: shown });
            sink_string_at("k-row", &line);
        }
    }
}

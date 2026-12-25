// effects: one user's work on a sheet, and the fake writes of what it shows.
use crate::{book::Book, format, history::History, names, report::{self, Layout}};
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

/// Desk is a session with the tools of the longer jobs: undo, names of ranges and number formats.
pub struct Desk {
    pub session: Session,
    past: History,
    pub names: names::Table,
    pub styles: format::Table,
}

impl Desk {
    pub fn new() -> Desk {
        
        Desk { session: Session::new(), past: History::new(), names: names::Table::new(), styles: format::Table::new() }
    }

    /// write types into a cell so that the entry can be taken back.
    pub fn write(&mut self, name: &str, input: &str) {
        
        if let Err(reason) = self.past.enter(&mut self.session.book, name, input) {
            self.session.fail(&reason);
        }
    }

    pub fn reject(&mut self, text: &str) {
        
        self.session.fail(text);
    }

    pub fn undo(&mut self) {
        
        if let Err(reason) = self.past.undo(&mut self.session.book) {
            self.session.fail(&reason);
        }
    }

    pub fn redo(&mut self) {
        
        if let Err(reason) = self.past.redo(&mut self.session.book) {
            self.session.fail(&reason);
        }
    }

    /// load types the fields of the lines into cells, from the cell at.
    pub fn load(&mut self, lines: &[String], at: Ref) {
        
        crate::load::lines(lines, at, |entry| {
            
            match entry {
                Ok((name, input)) => self.session.enter(&name, &input),
                Err(reason) => self.session.fail(&reason),
            }
        });
    }

    /// pending saves the list of the entries that can be taken back.
    pub fn pending(&mut self) {
        
        let text = self.past.describe();
        self.session.fs.write_file("undo.log", &text);
        sink_string_at("k-undo", &text);
    }

    /// sum writes into a cell the sum of a named range.
    pub fn sum(&mut self, cell: &str, name: &str) {
        
        match self.names.formula("SUM", name) {
            Some(formula) => self.write(cell, &formula),
            None => self.session.fail(&format!("no range named {name}")),
        }
    }

    pub fn list_names(&mut self) {
        
        let text = self.names.list();
        self.session.conn.write(Frame { kind: 3, n: 0, text: text.clone() });
        sink_string_at("k-names", &text);
    }

    pub fn page(&mut self, area: Range, layout: &Layout) {
        
        let text = report::page(&self.session.book, area, layout, &self.styles);
        self.session.conn.write(Frame { kind: 4, n: 0, text: text.clone() });
        sink_string_at("k-page", &text);
    }

    /// total saves the sum of the range as one row.
    pub fn total(&mut self, area: Range) {
        
        let amount = report::sum(&self.session.book, area);
        self.session.db.insert(Row { key: 1, name: "total".to_string(), qty: amount, note: String::new() });
        sink_string_at("k-total", &format!("total={amount}"));
    }
}

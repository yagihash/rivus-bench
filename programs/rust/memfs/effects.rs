// effects: the fake writes of the file system.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::model::Out;

fn row(line: &str) -> Row {
    
    Row { key: 0, name: line.to_string(), qty: 0, note: String::new() }
}

/// Effects are the fake writes of the file system: the listing goes over the network, the export and the close line into files, and the stat
/// line into the database.
pub struct Effects {
    conn: Conn,
    fs: Fs,
    db: Db,
}

impl Effects {
    pub fn new() -> Effects {
        
        Effects { conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }
}

impl Out for Effects {
    fn ls(&mut self, page: &str) {
        
        self.conn.write(Frame { kind: 1, n: 0, text: page.to_string() });
        sink_string_at("k-ls", page);
    }

    fn export(&mut self, line: &str) {
        
        self.fs.append("export", line);
        sink_string_at("k-export", line);
    }

    fn stat(&mut self, line: &str) {
        
        self.db.insert(row(line));
        sink_string_at("k-stat", line);
    }

    fn close(&mut self, line: &str) {
        
        self.fs.append("close", line);
        sink_string_at("k-close", line);
    }

    fn du(&mut self, line: &str) {
        
        self.db.insert(row(line));
        sink_string_at("k-du", line);
    }

    fn snap(&mut self, line: &str) {
        
        self.fs.append("snap", line);
        sink_string_at("k-snap", line);
    }

    fn mounts(&mut self, line: &str) {
        
        self.conn.write(Frame { kind: 2, n: 0, text: line.to_string() });
        sink_string_at("k-mounts", line);
    }

    fn journal(&mut self, line: &str) {
        
        self.fs.append("journal", line);
        sink_string_at("k-journal", line);
    }

    fn err(&mut self, text: &str) {
        
        self.fs.append("errors", text);
        sink_string_at("k-err", text);
    }

    fn feed(&mut self, line: &str) {
        
        self.conn.write(Frame { kind: 3, n: 0, text: line.to_string() });
        sink_string_at("k-feed", line);
    }

    fn audit(&mut self, line: &str) {
        
        self.fs.append("audit", line);
        sink_string_at("k-audit", line);
    }

    fn quota(&mut self, line: &str) {
        
        self.db.insert(row(line));
        sink_string_at("k-quota", line);
    }

    fn manifest(&mut self, line: &str) {
        
        self.fs.append("manifest", line);
        sink_string_at("k-manifest", line);
    }
}

/// Scratch is the out of the scratch copy: it keeps its export, and nothing else.
pub struct Scratch {
    fs: Fs,
}

impl Scratch {
    pub fn new() -> Scratch {
        
        Scratch { fs: Fs::new() }
    }
}

impl Out for Scratch {
    fn export(&mut self, line: &str) {
        
        self.fs.append("scratch", line);
        sink_string_at("k-scratch", line);
    }
}

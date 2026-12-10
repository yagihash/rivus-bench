// effects: the fake writes of the program: file, network and database, and the log.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::types::Out;

/// Effects is where the program writes to.
pub struct Effects {
    db: Db,
    net: Conn,
    fs: Fs,
}

impl Effects {
    pub fn new() -> Effects {
        {{probe}}
        Effects { db: Db::new(), net: Conn::new(), fs: Fs::new() }
    }
}

impl Out for Effects {
    /// file writes a line to a file.
    fn file(&mut self, path: &str, text: &str) {
        {{probe}}
        self.fs.append(path, text);
        {{sink "k-file"}}sink_string_at("k-file", format!("{}|{}", path, text));
    }

    /// net sends a frame to an address.
    fn net(&mut self, addr: &str, text: &str) {
        {{probe}}
        self.net.write(Frame { kind: 1, n: 0, text: format!("{} {}", addr, text) });
        {{sink "k-net"}}sink_string_at("k-net", format!("{} {}", addr, text));
    }

    /// db inserts a row; only its number is a sink.
    fn db(&mut self, n: i64, text: &str) {
        {{probe}}
        self.db.insert(Row { key: 1, name: String::new(), qty: n, note: text.to_string() });
        {{sink "k-db"}}sink_at("k-db", n);
    }

    /// log writes a log line.
    fn log(&mut self, line: &str) {
        {{probe}}
        self.fs.append("log", line);
        {{sink "k-log"}}sink_string_at("k-log", line);
    }
}

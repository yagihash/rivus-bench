// effects: the fake writes of the program: the access and error logs (files), the metrics (database) and the response (network).
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::types::{Out, Resp};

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
    fn log(&mut self, line: &str) {
        {{probe}}
        self.fs.append("access", line);
        {{sink "k-log"}}sink_string_at("k-log", line);
    }

    fn metric(&mut self, n: i64) {
        {{probe}}
        self.db.insert(Row { key: 1, name: String::new(), qty: n, note: String::new() });
        {{sink "k-met"}}sink_at("k-met", n);
    }

    fn err(&mut self, text: &str) {
        {{probe}}
        self.fs.append("errors", text);
        {{sink "k-err"}}sink_string_at("k-err", text);
    }

    fn respond(&mut self, r: &Resp) {
        {{probe}}
        self.net.write(Frame { kind: r.status, n: 0, text: r.text.clone() });
        {{sink "k-resp"}}sink_string_at("k-resp", format!("{} {}", r.status, r.text));
    }
}

impl Effects {
    /// tab reports what a table handler wrote.
    pub fn tab(&mut self, text: &str) {
        {{probe}}
        self.fs.append("table", text);
        {{sink "k-tab"}}sink_string_at("k-tab", text);
    }
}

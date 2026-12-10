// effects: the fake writes of the program: the rows of a store (database), the published changes (network) and the audit lines (file).
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::types::{Out, Rec, Store};

/// Table is the store of one repository: the rows are in the fake database and in a Vec that find and get read.
pub struct Table {
    db: Db,
    recs: Vec<Rec>,
}

impl Table {
    pub fn new() -> Table {
        {{probe}}
        Table { db: Db::new(), recs: Vec::new() }
    }
}

impl Store for Table {
    fn put(&mut self, key: &str, data: &str) {
        {{probe}}
        self.db.insert(Row { key: self.recs.len() as i64, name: key.to_string(), qty: 0, note: data.to_string() });
        {{sink "k-row"}}sink_string_at("k-row", format!("{}|{}", key, data));
        for i in 0..self.recs.len() {
            if self.recs[i].key == key {
                self.recs[i] = Rec { key: key.to_string(), data: data.to_string() };
                return;
            }
        }
        self.recs.push(Rec { key: key.to_string(), data: data.to_string() });
    }

    fn rows(&self) -> &[Rec] {
        {{probe}}
        &self.recs
    }
}

pub struct Effects {
    net: Conn,
    fs: Fs,
}

impl Effects {
    pub fn new() -> Effects {
        {{probe}}
        Effects { net: Conn::new(), fs: Fs::new() }
    }
}

impl Out for Effects {
    fn publish(&mut self, key: &str, data: &str) {
        {{probe}}
        self.net.write(Frame { kind: 1, n: 0, text: format!("{} {}", key, data) });
        {{sink "k-pub"}}sink_string_at("k-pub", format!("{} {}", key, data));
    }

    fn audit(&mut self, line: &str) {
        {{probe}}
        self.fs.append("audit", line);
        {{sink "k-audit"}}sink_string_at("k-audit", line);
    }

    fn cache_key(&mut self, key: &str) {
        {{probe}}
        {{sink "k-ckey"}}sink_string_at("k-ckey", key);
    }
}

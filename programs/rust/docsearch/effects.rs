// effects: the fake writes of the program: the snapshot, the audit file and the error log of the primary index, and the one snapshot file of
// the mirror.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::index::Out;
use crate::query::Log;
use crate::report;

/// Effects are the fake writes of the primary index: the snapshot, the audit file and the error log.
pub struct Effects {
    fs: Fs,
}

impl Effects {
    pub fn new() -> Effects {
        
        Effects { fs: Fs::new() }
    }
}

impl Out for Effects {
    fn terms(&mut self, line: &str) {
        
        self.fs.append("snapshot", line);
        sink_string_at("k-terms", line);
    }

    fn tags(&mut self, line: &str) {
        
        self.fs.append("snapshot", line);
        sink_string_at("k-tags", line);
    }

    fn names(&mut self, line: &str) {
        
        self.fs.append("snapshot", line);
        sink_string_at("k-names", line);
    }

    fn docs(&mut self, line: &str) {
        
        self.fs.append("snapshot", line);
        sink_string_at("k-docs", line);
    }

    fn audit(&mut self, line: &str) {
        
        self.fs.append("audit", line);
        sink_string_at("k-audit", line);
    }

    fn err(&mut self, text: &str) {
        
        self.fs.append("errors", text);
        sink_string_at("k-err", text);
    }
}

/// Mirror is the replica's out: one snapshot file for every section, and nothing else (the audit and the error text are the no-ops of
/// the trait).
pub struct Mirror {
    fs: Fs,
}

impl Mirror {
    pub fn new() -> Mirror {
        
        Mirror { fs: Fs::new() }
    }

    fn write(&mut self, line: &str) {
        
        self.fs.append("mirror", line);
        sink_string_at("k-mirror", line);
    }
}

impl Out for Mirror {
    fn terms(&mut self, line: &str) {
        
        self.write(line);
    }

    fn tags(&mut self, line: &str) {
        
        self.write(line);
    }

    fn names(&mut self, line: &str) {
        
        self.write(line);
    }

    fn docs(&mut self, line: &str) {
        
        self.write(line);
    }
}

/// Muted is the out of the index in the search scenarios: nothing of the snapshot is kept.
pub struct Muted;

impl Out for Muted {}

/// Qlog is the query log of the primary tenant: one file, and a sink for each kind of line.
pub struct Qlog {
    fs: Fs,
}

impl Qlog {
    pub fn new() -> Qlog {
        
        Qlog { fs: Fs::new() }
    }
}

impl Log for Qlog {
    fn query(&mut self, line: &str) {
        
        self.fs.append("query", line);
        sink_string_at("k-qlog", line);
    }

    fn page(&mut self, line: &str) {
        
        self.fs.append("query", line);
        sink_string_at("k-qpage", line);
    }

    fn hit(&mut self, line: &str) {
        
        self.fs.append("query", line);
        sink_string_at("k-qhits", line);
    }

    fn recent(&mut self, line: &str) {
        
        self.fs.append("query", line);
        sink_string_at("k-qrec", line);
    }

    fn snippet(&mut self, line: &str) {
        
        self.fs.append("query", line);
        sink_string_at("k-qsnip", line);
    }

    fn slow(&mut self, line: &str) {
        
        self.fs.append("alerts", line);
        sink_string_at("k-qslow", line);
    }

    fn cache_key(&mut self, key: &str) {
        
        self.fs.append("cache", key);
        sink_string_at("k-ckey", key);
    }
}

/// Quiet is the log of the second tenant: it keeps its query lines and cache keys, and nothing else.
pub struct Quiet {
    fs: Fs,
}

impl Quiet {
    pub fn new() -> Quiet {
        
        Quiet { fs: Fs::new() }
    }
}

impl Log for Quiet {
    fn query(&mut self, line: &str) {
        
        self.fs.append("query2", line);
        sink_string_at("k-qlog2", line);
    }

    fn cache_key(&mut self, key: &str) {
        
        self.fs.append("cache2", key);
        sink_string_at("k-ckey2", key);
    }
}

/// Silent is the query log of the report scenarios: the search that they run keeps no line.
pub struct Silent;

impl Log for Silent {}

/// Outbox is the fake writes of the report of the primary tenant: the page, the suggestions and the alert go over the network, the export
/// and the audit line into files, and the metric into the database.
pub struct Outbox {
    conn: Conn,
    fs: Fs,
    db: Db,
}

impl Outbox {
    pub fn new() -> Outbox {
        
        Outbox { conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }
}

impl report::Out for Outbox {
    fn page(&mut self, body: &str) {
        
        self.conn.write(Frame { kind: 1, n: 0, text: body.to_string() });
        sink_string_at("k-rpage", body);
    }

    fn export(&mut self, line: &str) {
        
        self.fs.append("export", line);
        sink_string_at("k-rexport", line);
    }

    fn metric(&mut self, line: &str) {
        
        self.db.insert(Row { key: 0, name: line.to_string(), qty: 0, note: String::new() });
        sink_string_at("k-rmetric", line);
    }

    fn audit(&mut self, line: &str) {
        
        self.fs.append("report-audit", line);
        sink_string_at("k-raudit", line);
    }

    fn err(&mut self, text: &str) {
        
        self.fs.append("report-errors", text);
        sink_string_at("k-rerr", text);
    }

    fn suggest(&mut self, list: &str) {
        
        self.conn.write(Frame { kind: 2, n: 0, text: list.to_string() });
        sink_string_at("k-rsuggest", list);
    }

    fn alert(&mut self, line: &str) {
        
        self.conn.write(Frame { kind: 3, n: 0, text: line.to_string() });
        sink_string_at("k-ralert", line);
    }
}

/// Sidebox is the report out of the second tenant: it keeps its metric and its audit line, and nothing else.
pub struct Sidebox {
    fs: Fs,
    db: Db,
}

impl Sidebox {
    pub fn new() -> Sidebox {
        
        Sidebox { fs: Fs::new(), db: Db::new() }
    }
}

impl report::Out for Sidebox {
    fn metric(&mut self, line: &str) {
        
        self.db.insert(Row { key: 0, name: line.to_string(), qty: 0, note: String::new() });
        sink_string_at("k-rmetric2", line);
    }

    fn audit(&mut self, line: &str) {
        
        self.fs.append("report-audit2", line);
        sink_string_at("k-raudit2", line);
    }
}

/// Replica is the report out of the mirror: it keeps the suggestion list, and nothing else.
pub struct Replica {
    conn: Conn,
}

impl Replica {
    pub fn new() -> Replica {
        
        Replica { conn: Conn::new() }
    }
}

impl report::Out for Replica {
    fn suggest(&mut self, list: &str) {
        
        self.conn.write(Frame { kind: 2, n: 0, text: list.to_string() });
        sink_string_at("k-rsuggest2", list);
    }
}

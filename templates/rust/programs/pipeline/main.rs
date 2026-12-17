// The entry of the batch pipeline: ingest -> stages built from closures -> fan-out to the receivers (store, push,
// aggregate) -> the sinks that read back from the database, the wire and the aggregate.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::out_push::Push;
use crate::out_store::Store;
use crate::pipe_ingest::ingest;
use crate::pipe_stage::{chain, Stage};
use crate::pipe_types::{fanout, mark_stage, Cell, Agg, Rec, Receiver, Tally};
use std::fmt::Write;

/// world is what every batch finds: a backlog with one row, and a file of tags when tags is set.
fn world(tags: bool) -> (Db, Fs) {
    {{probe}}
    let mut backlog = Db::new();
    backlog.insert(Row { key: {{source "p-bias"}}source_at("p-bias"), name: String::from("seed"), qty: 1, note: String::new() });
    let mut fs = Fs::new();
    if tags {
        fs.write_file("tags", &{{source "p-tag"}}source_string_at("p-tag"));
    }
    (backlog, fs)
}

/// feed puts two records on a connection: the first from the sources, the second with constants.
fn feed() -> Conn {
    {{probe}}
    let mut c = Conn::new();
    c.push(Frame { kind: 1, n: {{source "p-id"}}source_at("p-id"), text: {{source "p-name"}}source_string_at("p-name") });
    c.push(Frame { kind: 2, n: {{source "p-qty"}}source_at("p-qty"), text: String::new() });
    c.push(Frame { kind: 1, n: 2, text: String::from("bolt") });
    c.push(Frame { kind: 2, n: 3, text: String::new() });
    c
}

/// Log closes the log file when it goes out of scope.
struct Log<'a> {
    fs: &'a mut Fs,
}

impl Drop for Log<'_> {
    fn drop(&mut self) {
        {{probe}}
        self.fs.append("log", "--");
    }
}

/// finish logs the aggregate; format! calls its Display.
fn finish(fs: &mut Fs, agg: &Agg) {
    {{probe}}
    let log = Log { fs };
    let mut line = String::new();
    let _ = write!(line, "{}", agg);
    log.fs.append("log", &line);
}

/// batch is the entry of a run. cut caps the quantity, and note is the prefix of the messages.
fn batch(c: &mut Conn, backlog: &Db, fs: &mut Fs, cut: i64, note: String) {
    {{probe}}
    let tag = fs.read_all("tags");
    let norm_fn = {{layer "norm"}}move |mut r: Rec| {
        {{probe}}
        r.name = format!("{}/{}", r.name, tag);
        r
    };
    let norm = Stage::new("norm", norm_fn);
    let clip_fn = {{layer "clip"}}move |mut r: Rec| {
        {{probe}}
        if r.qty > cut {
            r.qty = cut;
            r.over = true;
        }
        r
    };
    let clip = Stage::new("clip", clip_fn);
    let mut stages = vec![norm, clip];
    if d() {
        stages.truncate(1);
    }
    let prefix_fn = {{layer "pfxfn"}}move |s: String| {
        {{probe}}
        format!("{}:{}", note, s)
    };
    let mut prefix = Stage::new("prefix", prefix_fn);
    let label_fn = {{layer "lblfn"}}|s: String| {
        {{probe}}
        format!("n:{}", s)
    };
    let mut label = Stage::new("label", label_fn);
    let (mut db, mut wire, mut agg) = (Db::new(), Conn::new(), Agg { sum: 0, n: 0 });
    {
        let mut rs: Vec<Box<dyn Receiver + '_>> = vec![
            Box::new(Store { db: &mut db, label: &mut label }),
            Box::new(Push { conn: &mut wire, prefix: &mut prefix }),
            Box::new(Tally { agg: &mut agg }),
        ];
        let recs = {{layer "ingest"}}ingest(c, backlog);
        for r in recs {
            let r = {{layer "chain"}}chain(r, &mut stages);
            {{layer "fan"}}fanout(&r, &mut rs);
        }
    }
    for row in db.scan() {
        {{sink "k-qty"}}sink_at("k-qty", row.qty);
        {{sink "k-name"}}sink_string_at("k-name", &row.name);
        {{sink "k-note"}}sink_string_at("k-note", &row.note);
    }
    for f in wire.sent() {
        {{sink "k-push"}}sink_string_at("k-push", &f.text);
    }
    let (total, _) = agg.{{layer "report"}}report();
    {{sink "k-total"}}sink_at("k-total", total);
    finish(fs, &agg);
}

// batch_ok runs the two records of the connection and the backlog; batch_seed runs the backlog alone, with constants for the cap and the prefix.
pub fn batch_ok() {
    {{probe}}
    let (backlog, mut fs) = world(true);
    let mut c = feed();
    batch(&mut c, &backlog, &mut fs, {{source "p-cut"}}source_at("p-cut"), {{source "p-note"}}source_string_at("p-note"));
}

pub fn batch_seed() {
    {{probe}}
    let (backlog, mut fs) = world(true);
    let mut c = Conn::new();
    batch(&mut c, &backlog, &mut fs, 100, String::from("n"));
}

/// batch_cell runs a marking stage over a list of two cells and reads the mark of each cell back.
pub fn batch_cell() {
    {{probe}}
    let mut cells = vec![Cell::default(), Cell::default()];
    {{layer "cmark"}}mark_stage(&mut cells, 0, {{source "p-cell"}}source_string_at("p-cell"));
    {{sink "k-cell0"}}sink_string_at("k-cell0", {{layer "cread"}}&cells[0].mark);
    {{sink "k-cell1"}}sink_string_at("k-cell1", &cells[1].mark);
}

use crate::rt::{p, sink, sink_string, source, source_string};

// depth--mix-7: for each type a flow function and its control, which differs from it in one line.

struct RowInt {
    v: i64,
    w: i64,
}

struct DbInt {
    rows: Vec<Box<RowInt>>,
}

struct RepoInt {
    db: Box<DbInt>,
}

struct StInt {
    repo: RepoInt,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:22:15 flow_int");
    let mut s = StInt { repo: RepoInt { db: Box::new(DbInt { rows: vec![Box::new(RowInt { v: 20, w: 30 }), Box::new(RowInt { v: 20, w: 30 })] }) } };
    s.repo.db.rows[0].v = source();
    sink(s.repo.db.rows[0].v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let mut s = StInt { repo: RepoInt { db: Box::new(DbInt { rows: vec![Box::new(RowInt { v: 20, w: 30 }), Box::new(RowInt { v: 20, w: 30 })] }) } };
    s.repo.db.rows[0].v = source();
    sink(s.repo.db.rows[0].w.clone());
}

struct RowString {
    v: String,
    w: String,
}

struct DbString {
    rows: Vec<Box<RowString>>,
}

struct RepoString {
    db: Box<DbString>,
}

struct StString {
    repo: RepoString,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:53:15 flow_string");
    let mut s = StString { repo: RepoString { db: Box::new(DbString { rows: vec![Box::new(RowString { v: "c20".to_string(), w: "c30".to_string() }), Box::new(RowString { v: "c20".to_string(), w: "c30".to_string() })] }) } };
    s.repo.db.rows[0].v = source_string();
    sink_string(s.repo.db.rows[0].v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:60:15 ctrl_string");
    let mut s = StString { repo: RepoString { db: Box::new(DbString { rows: vec![Box::new(RowString { v: "c20".to_string(), w: "c30".to_string() }), Box::new(RowString { v: "c20".to_string(), w: "c30".to_string() })] }) } };
    s.repo.db.rows[0].v = source_string();
    sink_string(s.repo.db.rows[0].w.clone());
}

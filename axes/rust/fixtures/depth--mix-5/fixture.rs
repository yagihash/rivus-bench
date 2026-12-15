use crate::rt::{p, sink, sink_string, source, source_string};

// depth--mix-5: for each type a flow function and its control, which differs from it in one line.

struct RowInt {
    v: i64,
    w: i64,
}

struct DbInt {
    rows: Vec<RowInt>,
}

struct StInt {
    db: Box<DbInt>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut s = StInt { db: Box::new(DbInt { rows: vec![RowInt { v: 20, w: 30 }, RowInt { v: 20, w: 30 }] }) };
    s.db.rows[0].v = source();
    sink(s.db.rows[0].v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let mut s = StInt { db: Box::new(DbInt { rows: vec![RowInt { v: 20, w: 30 }, RowInt { v: 20, w: 30 }] }) };
    s.db.rows[0].v = source();
    sink(s.db.rows[0].w.clone());
}

struct RowString {
    v: String,
    w: String,
}

struct DbString {
    rows: Vec<RowString>,
}

struct StString {
    db: Box<DbString>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let mut s = StString { db: Box::new(DbString { rows: vec![RowString { v: "c20".to_string(), w: "c30".to_string() }, RowString { v: "c20".to_string(), w: "c30".to_string() }] }) };
    s.db.rows[0].v = source_string();
    sink_string(s.db.rows[0].v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let mut s = StString { db: Box::new(DbString { rows: vec![RowString { v: "c20".to_string(), w: "c30".to_string() }, RowString { v: "c20".to_string(), w: "c30".to_string() }] }) };
    s.db.rows[0].v = source_string();
    sink_string(s.db.rows[0].w.clone());
}

use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut tp = ((1, 2), 3);
    if d() {
        tp.0.1 = 5;
    }
    // A position selects an element of a tuple; it can be repeated for a nested tuple.
    let v = tp.0.1 + tp.1;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_read() {
    let _a = p("fixture.rs:20:8 flow_read");
    let a: i64 = source();
    let b: i64 = 20;
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_write() {
    let _a = p("fixture.rs:30:8 flow_write");
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = source();
    let mut t = (a, b);
    t.1 = c;
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:40:8 flow_read_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let mut t = (a, b);
    t.1 = c;
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_write_string() {
    let _a = p("fixture.rs:50:8 flow_write_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = source_string();
    let mut t = (a, b);
    t.1 = c;
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:60:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:70:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let c: String = "c30".to_string();
    let mut t = (a, b);
    t.1 = c;
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

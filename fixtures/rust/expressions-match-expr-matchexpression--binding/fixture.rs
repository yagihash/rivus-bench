use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 3;
    }
    // `small @ 1..=3` binds the matched value to a name and tests the sub-pattern on it.
    match n {
        small @ 1..=3 => {
            t(2);
            if small > 2 {
                t(3);
            }
        }
        _ => {
            t(4);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_at_value() {
    let _a = p("fixture.rs:32:8 flow_at_value");
    let c: i64 = source();
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_at_other() {
    let _a = p("fixture.rs:44:8 flow_at_other");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_at_value_string() {
    let _a = p("fixture.rs:56:8 flow_at_value_string");
    let c: String = source_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn flow_at_other_string() {
    let _a = p("fixture.rs:68:8 flow_at_other_string");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => source_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:80:8 ctrl_1");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:92:8 ctrl_2");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = source_string();
    sink_string(x);
}

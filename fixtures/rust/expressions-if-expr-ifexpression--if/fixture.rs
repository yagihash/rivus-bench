use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    if d() {
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_if_then() {
    let _a = p("fixture.rs:16:8 flow_if_then");
    let x: i64 = if d() || 30 < 0 {
        source()
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_else() {
    let _a = p("fixture.rs:27:8 flow_if_else");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        source()
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond() {
    let _a = p("fixture.rs:38:8 flow_if_cond");
    let x: i64 = if d() || source() < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_string() {
    let _a = p("fixture.rs:49:8 flow_if_then_string");
    let x: String = if d() || 30 < 0 {
        source_string()
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_else_string() {
    let _a = p("fixture.rs:60:8 flow_if_else_string");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        source_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_cond_string() {
    let _a = p("fixture.rs:71:8 flow_if_cond_string");
    let x: String = if d() || source() < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:82:8 ctrl_1");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:93:8 ctrl_2");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = source_string();
    sink_string(x);
}

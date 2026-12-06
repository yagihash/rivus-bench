use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Declared without a value: it has to be assigned once on every path before it is read.
    let x;
    if d() {
        x = 2;
    } else {
        x = 3;
    }
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_init_then() {
    let _a = p("fixture.rs:21:8 flow_init_then");
    let x: i64;
    if d() || 30 < 0 {
        x = source();
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_else() {
    let _a = p("fixture.rs:33:8 flow_init_else");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = source();
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond() {
    let _a = p("fixture.rs:45:8 flow_init_cond");
    let x: i64;
    if d() || source() < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_string() {
    let _a = p("fixture.rs:57:8 flow_init_then_string");
    let x: String;
    if d() || 30 < 0 {
        x = source_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_else_string() {
    let _a = p("fixture.rs:69:8 flow_init_else_string");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = source_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_cond_string() {
    let _a = p("fixture.rs:81:8 flow_init_cond_string");
    let x: String;
    if d() || source() < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:93:8 ctrl_1");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:105:8 ctrl_2");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = source_string();
    sink_string(x);
}

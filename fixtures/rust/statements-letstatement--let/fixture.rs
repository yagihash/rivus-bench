use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut a = 1;
    if d() {
        a = 2;
    }
    let x = a + 1;
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_let_copy() {
    let _a = p("fixture.rs:19:8 flow_let_copy");
    let x: i64 = source();
    let y = x;
    let x: i64 = 20;
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn flow_let_shadow() {
    let _a = p("fixture.rs:33:8 flow_let_shadow");
    let x: i64 = 10;
    let y = x;
    let x: i64 = source();
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn flow_let_copy_string() {
    let _a = p("fixture.rs:47:8 flow_let_copy_string");
    let x: String = source_string();
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = "c30".to_string();
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}

pub fn flow_let_shadow_string() {
    let _a = p("fixture.rs:61:8 flow_let_shadow_string");
    let x: String = "c10".to_string();
    let y = x;
    let x: String = source_string();
    let _u: String = "c30".to_string();
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:75:8 ctrl_1");
    let x: i64 = 10;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = source();
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:89:8 ctrl_2");
    let x: String = "c10".to_string();
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = source_string();
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}

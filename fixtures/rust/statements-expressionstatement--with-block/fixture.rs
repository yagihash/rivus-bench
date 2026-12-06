use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An expression with a block is a statement without `;` (its value is `()`).
    if d() {
        t(2);
    }
    match d() {
        true => t(3),
        false => t(4),
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_block_write() {
    let _a = p("fixture.rs:21:8 flow_block_write");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = source();
    }
    sink(x);
}

pub fn flow_block_skip() {
    let _a = p("fixture.rs:31:8 flow_block_skip");
    let mut x: i64 = source();
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond() {
    let _a = p("fixture.rs:41:8 flow_block_cond");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || source() < 0 {
        x = 10;
    }
    sink(x);
}

pub fn flow_block_write_string() {
    let _a = p("fixture.rs:51:8 flow_block_write_string");
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = source_string();
    }
    sink_string(x);
}

pub fn flow_block_skip_string() {
    let _a = p("fixture.rs:61:8 flow_block_skip_string");
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn flow_block_cond_string() {
    let _a = p("fixture.rs:71:8 flow_block_cond_string");
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || source() < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:81:8 ctrl_1");
    let mut x: i64 = 20;
    let _u: i64 = source();
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:91:8 ctrl_2");
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

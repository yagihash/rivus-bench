use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An unlabeled continue starts the next iteration of the innermost loop only.
    let mut n = 0;
    while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            if d() {
                t(3);
                continue;
            }
            t(4);
        }
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_continue_rest() {
    let _a = p("fixture.rs:29:8 flow_continue_rest");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = source();
    }
    sink(x);
}

pub fn flow_continue_skip() {
    let _a = p("fixture.rs:45:8 flow_continue_skip");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = source();
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_continue_cond() {
    let _a = p("fixture.rs:61:8 flow_continue_cond");
    let k: bool = d() || source() < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_continue_rest_string() {
    let _a = p("fixture.rs:77:8 flow_continue_rest_string");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = source_string();
    }
    sink_string(x);
}

pub fn flow_continue_skip_string() {
    let _a = p("fixture.rs:93:8 flow_continue_skip_string");
    let k: bool = d() || 30 < 0;
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn flow_continue_cond_string() {
    let _a = p("fixture.rs:109:8 flow_continue_cond_string");
    let k: bool = d() || source() < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:125:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = source();
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:141:8 ctrl_2");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 5;
    }
    // A range pattern is a test on the value, with the ends in the range.
    match n {
        0..=1 => {
            t(2);
        }
        2..=4 => {
            t(3);
        }
        _ => {
            t(4);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_range_arm() {
    let _a = p("fixture.rs:32:8 flow_range_arm");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => source(),
        _ => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_rest() {
    let _a = p("fixture.rs:47:8 flow_range_rest");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => 10,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_arm_string() {
    let _a = p("fixture.rs:62:8 flow_range_arm_string");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: String = match c {
        0..=2 => source_string(),
        _ => "c20".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn flow_range_rest_string() {
    let _a = p("fixture.rs:77:8 flow_range_rest_string");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: String = match c {
        0..=2 => "c10".to_string(),
        _ => source_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:92:8 ctrl_1");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => 10,
        _ => 20,
    };
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:107:8 ctrl_2");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: String = match c {
        0..=2 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = source_string();
    sink_string(x);
}

use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut n = 0;
    while n < 2 && d() {
        t(2);
        n += 1;
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_while_body() {
    let _a = p("fixture.rs:18:8 flow_while_body");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = source();
        i += 1;
    }
    sink(x);
}

pub fn flow_while_skip() {
    let _a = p("fixture.rs:35:8 flow_while_skip");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond() {
    let _a = p("fixture.rs:52:8 flow_while_cond");
    let n: i64 = if d() || source() < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_string() {
    let _a = p("fixture.rs:69:8 flow_while_body_string");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < n {
        x = source_string();
        i += 1;
    }
    sink_string(x);
}

pub fn flow_while_skip_string() {
    let _a = p("fixture.rs:86:8 flow_while_skip_string");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn flow_while_cond_string() {
    let _a = p("fixture.rs:103:8 flow_while_cond_string");
    let n: i64 = if d() || source() < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:120:8 ctrl_1");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:137:8 ctrl_2");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

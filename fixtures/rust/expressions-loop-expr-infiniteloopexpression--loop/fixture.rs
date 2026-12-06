use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Left by break; there is no condition.
    let mut n = 0;
    loop {
        t(2);
        if n >= 2 || d() {
            t(3);
            break;
        }
        t(4);
        n += 1;
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_loop_body() {
    let _a = p("fixture.rs:24:8 flow_loop_body");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = source();
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_skip() {
    let _a = p("fixture.rs:44:8 flow_loop_skip");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_exit() {
    let _a = p("fixture.rs:64:8 flow_loop_exit");
    let n: i64 = if d() || source() < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_body_string() {
    let _a = p("fixture.rs:84:8 flow_loop_body_string");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = source_string();
        i += 1;
    }
    sink_string(x);
}

pub fn flow_loop_skip_string() {
    let _a = p("fixture.rs:104:8 flow_loop_skip_string");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn flow_loop_exit_string() {
    let _a = p("fixture.rs:124:8 flow_loop_exit_string");
    let n: i64 = if d() || source() < 0 {
        0
    } else {
        1
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:144:8 ctrl_1");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:164:8 ctrl_2");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // A label lets continue start the next iteration of the outer loop from the inner one.
    let mut n = 0;
    'outer: while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            if d() {
                t(3);
                continue 'outer;
            }
            t(4);
        }
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_label_rest() {
    let _a = p("fixture.rs:29:8 flow_label_rest");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = source();
        }
    }
    sink(x);
}

pub fn flow_label_skip() {
    let _a = p("fixture.rs:49:8 flow_label_skip");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = source();
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    sink(x);
}

pub fn flow_label_cond() {
    let _a = p("fixture.rs:69:8 flow_label_cond");
    let k: bool = d() || source() < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    sink(x);
}

pub fn flow_label_rest_string() {
    let _a = p("fixture.rs:89:8 flow_label_rest_string");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = source_string();
        }
    }
    sink_string(x);
}

pub fn flow_label_skip_string() {
    let _a = p("fixture.rs:109:8 flow_label_skip_string");
    let k: bool = d() || 30 < 0;
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = "c10".to_string();
        }
    }
    sink_string(x);
}

pub fn flow_label_cond_string() {
    let _a = p("fixture.rs:129:8 flow_label_cond_string");
    let k: bool = d() || source() < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = "c10".to_string();
        }
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:149:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = source();
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:169:8 ctrl_2");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = "c10".to_string();
        }
    }
    sink_string(x);
}

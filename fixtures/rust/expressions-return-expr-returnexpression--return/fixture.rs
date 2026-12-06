use crate::rt::{d, p, t};

// Leaves the loop and the function at once: the call ends with `return` before the closing brace.
fn early() {
    let _a = p("fixture.rs:4:4 early");
    t(10);
    let mut n = 0;
    loop {
        t(11);
        if n >= 1 || d() {
            t(12);
            return;
        }
        n += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    early();
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_return_early() {
    let _a = p("fixture.rs:29:8 flow_return_early");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:31:8 run");
        *o = source();
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn flow_return_late() {
    let _a = p("fixture.rs:47:8 flow_return_late");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:49:8 run");
        *o = 10;
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = source();
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn flow_return_skip() {
    let _a = p("fixture.rs:65:8 flow_return_skip");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:67:8 run");
        *o = 10;
        if d() {
            return;
        }
        if source() < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn flow_return_early_string() {
    let _a = p("fixture.rs:83:8 flow_return_early_string");
    fn run(o: &mut String) {
        let _a = p("fixture.rs:85:8 run");
        *o = source_string();
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = "c20".to_string();
    }
    let mut x: String = "c40".to_string();
    run(&mut x);
    sink_string(x);
}

pub fn flow_return_late_string() {
    let _a = p("fixture.rs:101:8 flow_return_late_string");
    fn run(o: &mut String) {
        let _a = p("fixture.rs:103:8 run");
        *o = "c10".to_string();
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = source_string();
    }
    let mut x: String = "c40".to_string();
    run(&mut x);
    sink_string(x);
}

pub fn flow_return_skip_string() {
    let _a = p("fixture.rs:119:8 flow_return_skip_string");
    fn run(o: &mut String) {
        let _a = p("fixture.rs:121:8 run");
        *o = "c10".to_string();
        if d() {
            return;
        }
        if source() < 0 {
            return;
        }
        *o = "c20".to_string();
    }
    let mut x: String = "c40".to_string();
    run(&mut x);
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:137:8 ctrl_1");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:139:8 run");
        *o = 10;
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = source();
    run(&mut x);
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:155:8 ctrl_2");
    fn run(o: &mut String) {
        let _a = p("fixture.rs:157:8 run");
        *o = "c10".to_string();
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = "c20".to_string();
    }
    let mut x: String = source_string();
    run(&mut x);
    sink_string(x);
}

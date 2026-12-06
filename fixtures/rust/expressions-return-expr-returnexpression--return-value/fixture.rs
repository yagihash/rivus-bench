use crate::rt::{d, p, t};

// Returns n + 1 from inside the loop, or 0 when the loop ends.
fn find(limit: u32) -> u32 {
    let _a = p("fixture.rs:4:4 find");
    t(10);
    let mut n = 0;
    while n < limit {
        t(11);
        if d() {
            t(12);
            return n + 1;
        }
        n += 1;
    }
    t(13);
    0
}

// The call of this function ends with `panic` when v is 2; the driver catches it.
fn check(v: u32) {
    let _a = p("fixture.rs:21:4 check");
    t(20);
    if v > 1 {
        t(21);
        panic!("too big");
    }
    t(22);
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    let v = find(2);
    check(v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_return_a() {
    let _a = p("fixture.rs:43:8 flow_return_a");
    fn run() -> i64 {
        let _a = p("fixture.rs:45:8 run");
        if d() {
            return source();
        }
        if 30 < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn flow_return_tail() {
    let _a = p("fixture.rs:60:8 flow_return_tail");
    fn run() -> i64 {
        let _a = p("fixture.rs:62:8 run");
        if d() {
            return 10;
        }
        if 30 < 0 {
            return 0;
        }
        source()
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn flow_return_cond() {
    let _a = p("fixture.rs:77:8 flow_return_cond");
    fn run() -> i64 {
        let _a = p("fixture.rs:79:8 run");
        if d() {
            return 10;
        }
        if source() < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn flow_return_a_string() {
    let _a = p("fixture.rs:94:8 flow_return_a_string");
    fn run() -> String {
        let _a = p("fixture.rs:96:8 run");
        if d() {
            return source_string();
        }
        if 30 < 0 {
            return String::new();
        }
        "c20".to_string()
    }
    let _u: String = "c40".to_string();
    let r = run();
    sink_string(r);
}

pub fn flow_return_tail_string() {
    let _a = p("fixture.rs:111:8 flow_return_tail_string");
    fn run() -> String {
        let _a = p("fixture.rs:113:8 run");
        if d() {
            return "c10".to_string();
        }
        if 30 < 0 {
            return String::new();
        }
        source_string()
    }
    let _u: String = "c40".to_string();
    let r = run();
    sink_string(r);
}

pub fn flow_return_cond_string() {
    let _a = p("fixture.rs:128:8 flow_return_cond_string");
    fn run() -> String {
        let _a = p("fixture.rs:130:8 run");
        if d() {
            return "c10".to_string();
        }
        if source() < 0 {
            return String::new();
        }
        "c20".to_string()
    }
    let _u: String = "c40".to_string();
    let r = run();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:145:8 ctrl_1");
    fn run() -> i64 {
        let _a = p("fixture.rs:147:8 run");
        if d() {
            return 10;
        }
        if 30 < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = source();
    let r = run();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:162:8 ctrl_2");
    fn run() -> String {
        let _a = p("fixture.rs:164:8 run");
        if d() {
            return "c10".to_string();
        }
        if 30 < 0 {
            return String::new();
        }
        "c20".to_string()
    }
    let _u: String = source_string();
    let r = run();
    sink_string(r);
}

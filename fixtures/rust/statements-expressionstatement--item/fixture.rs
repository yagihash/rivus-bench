use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    if d() {
        // An item declared in a block is a statement of it; it is visible in the whole block.
        fn inner(v: i32) -> i32 {
            let _a = p("fixture.rs:8:12 inner");
            v + 1
        }
        t(inner(1));
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_item_call() {
    let _a = p("fixture.rs:21:8 flow_item_call");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("fixture.rs:23:8 inner");
        let _w = w;
        v
    }
    let a: i64 = source();
    let u: i64 = 20;
    let r = inner(a, u);
    sink(r);
}

pub fn flow_item_call_string() {
    let _a = p("fixture.rs:34:8 flow_item_call_string");
    fn inner(v: String, w: String) -> String {
        let _a = p("fixture.rs:36:8 inner");
        let _w = w;
        v
    }
    let a: String = source_string();
    let u: String = "c20".to_string();
    let r = inner(a, u);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:47:8 ctrl_1");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("fixture.rs:49:8 inner");
        let _w = w;
        v
    }
    let a: i64 = 10;
    let u: i64 = source();
    let r = inner(a, u);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:60:8 ctrl_2");
    fn inner(v: String, w: String) -> String {
        let _a = p("fixture.rs:62:8 inner");
        let _w = w;
        v
    }
    let a: String = "c10".to_string();
    let u: String = source_string();
    let r = inner(a, u);
    sink_string(r);
}

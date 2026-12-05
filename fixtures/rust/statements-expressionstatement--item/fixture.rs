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

use crate::rt::{sink, source};

pub fn flow_item_call() {
    let _a = p("fixture.rs:21:8 flow_item_call");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("fixture.rs:23:8 inner");
        let _w = w;
        v
    }
    let r = inner(source(), 20);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:32:8 ctrl_1");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("fixture.rs:34:8 inner");
        let _w = w;
        v
    }
    let r = inner(10, source());
    sink(r);
}

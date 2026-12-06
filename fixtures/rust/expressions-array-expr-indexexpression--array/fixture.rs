use crate::rt::{d, p, t};
pub fn fixture() {
    let _a = p("fixture.rs:2:8 fixture");
    t(1);
    // Indexing an array is built in: nothing of the fixture is called.
    let a = [10, 20, 30];
    let mut i = 0;
    if d() {
        i = 1;
    }
    t(100 + a[i]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_first() {
    let _a = p("fixture.rs:19:8 flow_first");
    let _k = 40;
    let a = [source(), 20];
    let i = (30 & 1) as usize;
    sink(a[0] * 100000 + a[1] * 100 + a[i]);
}

pub fn flow_second() {
    let _a = p("fixture.rs:27:8 flow_second");
    let _k = 40;
    let a = [10, source()];
    let i = (30 & 1) as usize;
    sink(a[0] * 100000 + a[1] * 100 + a[i]);
}

pub fn flow_select() {
    let _a = p("fixture.rs:35:8 flow_select");
    let _k = 40;
    let a = [10, 20];
    let i = (source() & 1) as usize;
    sink(a[0] * 100000 + a[1] * 100 + a[i]);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:43:8 ctrl_1");
    let _k = source();
    let a = [10, 20];
    let i = (30 & 1) as usize;
    sink(a[0] * 100000 + a[1] * 100 + a[i]);
}

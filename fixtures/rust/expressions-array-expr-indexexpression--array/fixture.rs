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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_first() {
    let _a = p("fixture.rs:19:8 flow_first");
    let _k = 40;
    let x = source();
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn flow_second() {
    let _a = p("fixture.rs:32:8 flow_second");
    let _k = 40;
    let x = 10;
    let y = source();
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn flow_select() {
    let _a = p("fixture.rs:45:8 flow_select");
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((source() / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn flow_first_string() {
    let _a = p("fixture.rs:58:8 flow_first_string");
    let _k = "c40".to_string();
    let x = source_string();
    let y = "c20".to_string();
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink_string(r);
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:71:8 flow_second_string");
    let _k = "c40".to_string();
    let x = "c10".to_string();
    let y = source_string();
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink_string(r);
}

pub fn flow_select_string() {
    let _a = p("fixture.rs:84:8 flow_select_string");
    let _k = "c40".to_string();
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let i = ((source() / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:97:8 ctrl_1");
    let _k = source();
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:110:8 ctrl_2");
    let _k = source_string();
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink_string(r);
}

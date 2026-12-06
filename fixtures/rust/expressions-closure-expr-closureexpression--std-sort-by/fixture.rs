use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // sort_by calls the comparator. Two elements need exactly one comparison in every sort algorithm, so the truth does not depend on
    // the sort that std uses.
    let mut v = vec![2, 1];
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:9:15 closure");
        t(2);
        a.cmp(b)
    });
    t(100 + v[0]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_element_first() {
    let _a = p("fixture.rs:22:8 flow_element_first");
    let i1: i64 = source();
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:28:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_element_second() {
    let _a = p("fixture.rs:38:8 flow_element_second");
    let i1: i64 = 10;
    let i2: i64 = source();
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:44:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_element_first_string() {
    let _a = p("fixture.rs:54:8 flow_element_first_string");
    let i1: String = source_string();
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = "c30".to_string();
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:60:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_element_second_string() {
    let _a = p("fixture.rs:70:8 flow_element_second_string");
    let i1: String = "c10".to_string();
    let i2: String = source_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = "c30".to_string();
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:76:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = source();
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:92:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:102:8 ctrl_2");
    let i1: String = "c10".to_string();
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = source_string();
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:108:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

use crate::rt::{d, p, t};

// A value of the fixture with its own `Drop`: the mark in `drop` is the id of the part that is dropped.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

// The parameter is a plain pattern, a tuple that is taken apart: `a` and `b` are the parts of the argument. They are dropped when the function ends,
// the last binding first, so the drop order of the parts shows in the truth.
fn take((a, b): (D, D), pick: bool) {
    let _a = p("fixture.rs:17:4 take");
    t(2);
    if pick {
        t(a.id);
    } else {
        t(b.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    take((D { id: 11 }, D { id: 12 }), d());
    t(9);
}


// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_part_first_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first() {
    let _a = p("fixture.rs:41:8 flow_part_first");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_cat((a, b));
    sink(r);
}

fn flow_part_second_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_second() {
    let _a = p("fixture.rs:52:8 flow_part_second");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let r = flow_part_second_cat((a, b));
    sink(r);
}

fn flow_part_first_string_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string() {
    let _a = p("fixture.rs:63:8 flow_part_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_cat((a, b));
    sink_string(r);
}

fn flow_part_second_string_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_second_string() {
    let _a = p("fixture.rs:74:8 flow_part_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let u: String = "c30".to_string();
    let r = flow_part_second_string_cat((a, b));
    sink_string(r);
}

fn ctrl_1_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1() {
    let _a = p("fixture.rs:85:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let r = ctrl_1_cat((a, b));
    sink(r);
}

fn ctrl_2_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2() {
    let _a = p("fixture.rs:96:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = source_string();
    let r = ctrl_2_cat((a, b));
    sink_string(r);
}

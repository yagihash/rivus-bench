use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:8:8 drop");
        t(self.0);
    }
}

// A slice is borrowed: the function reads through `&[D]` and nothing is dropped when it returns; the owner of the array drops its elements.
fn first(xs: &[D]) -> i32 {
    let _a = p("fixture.rs:15:4 first");
    t(3);
    xs[0].0
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let x = D(11);
    let y = D(12);
    let a = [x, y];
    t(2);
    let mut n = 0;
    if d() {
        n = first(&a[..]);
    }
    t(100 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlMix { fn fl_mix(self, o: Self) -> Self; }
impl FlMix for i64 {
    fn fl_mix(self, o: i64) -> i64 {
        let _a = p("fixture.rs:42:8 FlMix::fl_mix");
        self - o
    }
}
impl FlMix for String {
    fn fl_mix(self, o: String) -> String {
        let _a = p("fixture.rs:48:8 FlMix::fl_mix");
        format!("{}{}", self, o)
    }
}

pub fn flow_elem_first() {
    let _a = p("fixture.rs:54:8 flow_elem_first");
    let a: i64 = source();
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn flow_elem_second() {
    let _a = p("fixture.rs:67:8 flow_elem_second");
    let a: i64 = 10;
    let b: i64 = source();
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn flow_elem_first_string() {
    let _a = p("fixture.rs:80:8 flow_elem_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn flow_elem_second_string() {
    let _a = p("fixture.rs:93:8 flow_elem_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:106:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = source();
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:119:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = source_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

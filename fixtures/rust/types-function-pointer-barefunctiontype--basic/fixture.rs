use crate::rt::{d, p, t};

// Two functions of one type: the pointer holds one of them, and the call `f(10)` has the callee that the decision chose.
fn inc(x: i32) -> i32 {
    let _a = p("fixture.rs:4:4 inc");
    t(2);
    x + 1
}

fn dec(x: i32) -> i32 {
    let _a = p("fixture.rs:10:4 dec");
    t(3);
    x - 1
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let mut f: fn(i32) -> i32 = inc;
    if d() {
        f = dec;
    }
    let y = f(10);
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlStep {
    fn fl_up(self) -> Self;
    fn fl_down(self) -> Self;
}
impl FlStep for i64 {
    fn fl_up(self) -> i64 { self + 1 }
    fn fl_down(self) -> i64 { self - 1 }
}
impl FlStep for String {
    fn fl_up(mut self) -> String {
        let _a = p("fixture.rs:41:8 FlStep::fl_up");
        self.push('1');
        self
    }
    fn fl_down(mut self) -> String {
        let _a = p("fixture.rs:46:8 FlStep::fl_down");
        self.push('2');
        self
    }
}

fn fl_inc<T: FlStep>(x: T) -> T {
    let _a = p("fixture.rs:53:4 fl_inc");
    x.fl_up()
}
fn fl_dec<T: FlStep>(x: T) -> T {
    let _a = p("fixture.rs:57:4 fl_dec");
    x.fl_down()
}

pub fn flow_arg() {
    let _a = p("fixture.rs:62:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:75:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let f: fn(String) -> String = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:88:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:101:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let f: fn(String) -> String = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink_string(r);
}

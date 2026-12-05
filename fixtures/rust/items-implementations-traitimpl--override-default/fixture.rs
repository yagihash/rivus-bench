use crate::rt::{p, t};

trait Speak {
    fn name(&self) -> i32;

    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:6:8 speak");
        t(5);
        self.name()
    }
}

struct Quiet;

impl Speak for Quiet {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:16:8 name");
        t(6);
        1
    }
}

struct Loud;

// The impl writes its own `speak`: calls on a Loud reach it, and the trait's default body is not run.
impl Speak for Loud {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:27:8 name");
        t(7);
        2
    }

    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:33:8 speak");
        t(8);
        self.name() + 10
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:40:8 fixture");
    t(1);
    let a = Quiet.speak();
    let b = Loud.speak();
    t(100 + a + b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlG {
    fn fl_v(&self) -> i64;
    fn fl_m(&self) -> i64 {
        let _a = p("fixture.rs:55:8 FlG::fl_m");
        self.fl_v()
    }
}
struct FlX { v: i64 }
struct FlY { v: i64 }
impl FlG for FlX {
    fn fl_v(&self) -> i64 { self.v }
}
impl FlG for FlY {
    fn fl_v(&self) -> i64 { self.v }
    fn fl_m(&self) -> i64 {
        let _a = p("fixture.rs:67:8 FlY::fl_m");
        self.fl_v() + 1
    }
}

pub fn flow_default_body() {
    let _a = p("fixture.rs:73:8 flow_default_body");
    let x = FlX { v: source() };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink(r);
}

pub fn flow_override_body() {
    let _a = p("fixture.rs:87:8 flow_override_body");
    let x = FlX { v: 10 };
    let y = FlY { v: source() };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:101:8 ctrl_1");
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = source();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink(r);
}

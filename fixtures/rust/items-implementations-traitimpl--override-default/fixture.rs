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

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:55:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:61:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}

trait FlG<T> {
    fn fl_v(&self) -> T;
    fn fl_m(&self) -> T {
        let _a = p("fixture.rs:70:8 FlG::fl_m");
        self.fl_v()
    }
}
struct FlX<T> { v: T }
struct FlY<T> { v: T }
impl<T: Clone> FlG<T> for FlX<T> {
    fn fl_v(&self) -> T {
        let _a = p("fixture.rs:78:8 FlX::fl_v");
        self.v.clone()
    }
}
impl<T: Clone + FlBump> FlG<T> for FlY<T> {
    fn fl_v(&self) -> T {
        let _a = p("fixture.rs:84:8 FlY::fl_v");
        self.v.clone()
    }
    fn fl_m(&self) -> T {
        let _a = p("fixture.rs:88:8 FlY::fl_m");
        let v = self.fl_v();
        v.fl_bump()
    }
}

pub fn flow_default_body() {
    let _a = p("fixture.rs:95:8 flow_default_body");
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
    let _a = p("fixture.rs:109:8 flow_override_body");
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

pub fn flow_default_body_string() {
    let _a = p("fixture.rs:123:8 flow_default_body_string");
    let x = FlX { v: source_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn flow_override_body_string() {
    let _a = p("fixture.rs:137:8 flow_override_body_string");
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: source_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:151:8 ctrl_1");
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

pub fn ctrl_2() {
    let _a = p("fixture.rs:165:8 ctrl_2");
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = source_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

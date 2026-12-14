use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

// A supertrait: every Greeter is a Named, so a default method of Greeter can call `name`.
trait Greeter: Named {
    fn greet(&self) -> i32 {
        let _a = p("fixture.rs:8:8 greet");
        t(5);
        self.name() + 10
    }
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:18:8 name");
        t(6);
        1
    }
}

impl Greeter for Dog {}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    let v = Dog.greet();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:41:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:47:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}

trait FlSup<T> {
    fn fl_a(&self) -> T;
}
trait FlSub<T: FlBump>: FlSup<T> {
    fn fl_b(&self) -> T {
        let _a = p("fixture.rs:58:8 FlSub::fl_b");
        let v = self.fl_a();
        v.fl_bump()
    }
}
struct FlCell<T> { v: T }
impl<T: Clone> FlSup<T> for FlCell<T> {
    fn fl_a(&self) -> T {
        let _a = p("fixture.rs:66:8 FlCell::fl_a");
        self.v.clone()
    }
}
impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}

pub fn flow_receiver() {
    let _a = p("fixture.rs:73:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:81:8 flow_receiver_string");
    let c = FlCell { v: source_string() };
    let u: String = "c20".to_string();
    let r = c.fl_b();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_b();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:97:8 ctrl_2");
    let c = FlCell { v: "c10".to_string() };
    let u: String = source_string();
    let r = c.fl_b();
    sink_string(r);
}

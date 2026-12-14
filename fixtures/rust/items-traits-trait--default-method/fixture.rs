use crate::rt::{p, t};
trait Speak {
    fn name(&self) -> i32;

    // A default method: it has a body in the trait, and it calls the required `name`, which the impl decides.
    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:6:8 speak");
        t(5);
        self.name()
    }
}

struct Dog;

impl Speak for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:16:8 name");
        t(6);
        1
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let v = Dog.speak();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlDbl { fn fl_dbl(self) -> Self; }
impl FlDbl for i64 {
    fn fl_dbl(self) -> i64 {
        let _a = p("fixture.rs:37:8 FlDbl::fl_dbl");
        self * 2
    }
}
impl FlDbl for String {
    fn fl_dbl(self) -> String {
        let _a = p("fixture.rs:43:8 FlDbl::fl_dbl");
        format!("{}{}", self, self)
    }
}

trait FlG<T: FlDbl> {
    fn fl_v(&self) -> T;
    fn fl_twice(&self) -> T {
        let _a = p("fixture.rs:51:8 FlG::fl_twice");
        let v = self.fl_v();
        v.fl_dbl()
    }
}
struct FlCell<T> { v: T }
impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
    fn fl_v(&self) -> T {
        let _a = p("fixture.rs:59:8 FlCell::fl_v");
        self.v.clone()
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:65:8 flow_receiver");
    let c = FlCell { v: source() };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:73:8 flow_receiver_string");
    let c = FlCell { v: source_string() };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:81:8 ctrl_1");
    let c = FlCell { v: 10 };
    let u: i64 = source();
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:89:8 ctrl_2");
    let c = FlCell { v: "c10".to_string() };
    let u: String = source_string();
    let r = c.fl_twice();
    sink_string(r);
}

use crate::rt::{p, t};
trait Named {
    fn id(&self) -> i32;
}

trait Loud {
    fn id(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:13:8 id");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:21:8 id");
        t(6);
        2
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = <Dog as Named>::id(&Dog);
    let b = <Dog as Loud>::id(&Dog);
    t(100 + a + b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:43:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:49:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}

trait FlN<T> { fn fl_n(&self) -> T; }
struct FlDog<T> { v: T }
struct FlCat<T> { v: T }
impl<T: Clone> FlN<T> for FlDog<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:60:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:66:8 FlCat::fl_n");
        let v = self.v.clone();
        v.fl_bump()
    }
}

pub fn flow_receiver() {
    let _a = p("fixture.rs:73:8 flow_receiver");
    let dog = FlDog { v: source() };
    let u: i64 = 20;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    sink(r);
}

pub fn flow_receiver_string() {
    let _a = p("fixture.rs:81:8 flow_receiver_string");
    let dog = FlDog { v: source_string() };
    let u: String = "c20".to_string();
    let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let u: i64 = source();
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:97:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let u: String = source_string();
    let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
    sink_string(r);
}

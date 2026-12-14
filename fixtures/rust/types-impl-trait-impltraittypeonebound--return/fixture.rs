use crate::rt::{p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(5);
        1
    }
}

// `impl Named` in return position: the caller only knows it is a Named; the value is a Dog.
fn make() -> impl Named {
    let _a = p("fixture.rs:18:4 make");
    t(7);
    Dog
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let x = make();
    let v = x.name();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:39:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:45:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}

trait FlN<T> { fn fl_n(&self) -> T; }
struct FlDog<T> { v: T }
struct FlCat<T> { v: T }
impl<T: Clone> FlN<T> for FlDog<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:56:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:62:8 FlCat::fl_n");
        let v = self.v.clone();
        v.fl_bump()
    }
}
fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }

pub fn flow_call_return() {
    let _a = p("fixture.rs:70:8 flow_call_return");
    let a: i64 = source();
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn flow_call_return_string() {
    let _a = p("fixture.rs:79:8 flow_call_return_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:88:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:97:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

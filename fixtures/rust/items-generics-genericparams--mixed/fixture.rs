use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:9:8 name");
        t(5);
        1
    }
}

// A lifetime, a type and a const parameter, in this order.
fn run<'a, T: Named, const N: usize>(x: &'a T) -> i32 {
    let _a = p("fixture.rs:17:4 run");
    t(7);
    x.name() + N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let v = run::<Dog, 10>(&Dog);
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:37:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:43:8 acc");
        format!("{}{}", self, v)
    }
}
trait FlN {
    type Out;
    fn fl_n(&self) -> Self::Out;
}
struct FlDog<V> { v: V }
struct FlCat<V> { v: V }
impl<V: Acc + Clone> FlN for FlDog<V> {
    type Out = V;
    fn fl_n(&self) -> V {
        let _a = p("fixture.rs:56:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<V: Acc + Clone> FlN for FlCat<V> {
    type Out = V;
    fn fl_n(&self) -> V {
        let _a = p("fixture.rs:63:8 FlCat::fl_n");
        self.v.acc(&self.v)
    }
}
fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
    let _a = p("fixture.rs:68:4 fl_mix");
    let _n = N;
    x.fl_n()
}

pub fn flow_call() {
    let _a = p("fixture.rs:74:8 flow_call");
    let dog = FlDog { v: source() };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    sink(r);
}

pub fn flow_call_string() {
    let _a = p("fixture.rs:82:8 flow_call_string");
    let dog = FlDog { v: source_string() };
    let u: String = "c20".to_string();
    let r = fl_mix::<FlDog<String>, 2>(&dog);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:90:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let u: i64 = source();
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:98:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let u: String = source_string();
    let r = fl_mix::<FlDog<String>, 2>(&dog);
    sink_string(r);
}

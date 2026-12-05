use crate::rt::{p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

trait Loud {
    fn volume(&self) -> i32;
}

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:13:8 name");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn volume(&self) -> i32 {
        let _a = p("fixture.rs:21:8 volume");
        t(6);
        2
    }
}

// A type parameter with two trait bounds: both traits' methods can be called on it.
fn both<T: Named + Loud>(x: &T) -> i32 {
    let _a = p("fixture.rs:29:4 both");
    t(7);
    let n = x.name();
    n + x.volume()
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let v = both(&Dog);
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlN {
    fn fl_n(&self) -> i64;
}
trait FlLoud {
    fn fl_l(&self) -> i64;
}
struct FlDog { v: i64, w: i64 }
impl FlN for FlDog {
    fn fl_n(&self) -> i64 { self.v }
}
impl FlLoud for FlDog {
    fn fl_l(&self) -> i64 { self.w }
}
fn fl_both<T: FlN + FlLoud>(x: &T) -> i64 {
    let _a = p("fixture.rs:61:4 fl_both");
    let a = x.fl_n();
    let b = x.fl_l();
    a - b
}

pub fn flow_first_bound() {
    let _a = p("fixture.rs:68:8 flow_first_bound");
    let dog = FlDog { v: source(), w: 20 };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_second_bound() {
    let _a = p("fixture.rs:76:8 flow_second_bound");
    let dog = FlDog { v: 10, w: source() };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:84:8 ctrl_1");
    let dog = FlDog { v: 10, w: 20 };
    let u: i64 = source();
    let r = fl_both(&dog);
    sink(r);
}

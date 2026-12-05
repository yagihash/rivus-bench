use crate::rt::{d, p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(6);
        1
    }
}

struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:20:8 name");
        t(7);
        2
    }
}

fn call(x: &dyn Named) -> i32 {
    let _a = p("fixture.rs:27:4 call");
    t(8);
    x.name()
}

// Which impl runs is decided by `d()` at run time: the call through the trait object reaches `Dog`'s or `Cat`'s.
pub fn fixture() {
    let _a = p("fixture.rs:34:8 fixture");
    t(1);
    let dog = Dog;
    let cat = Cat;
    let x: &dyn Named = if d() { &dog } else { &cat };
    let v = call(x);
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlN {
    fn fl_n(&self) -> i64;
    fn fl_dbl(&self) -> i64 {
        let _a = p("fixture.rs:51:8 FlN::fl_dbl");
        self.fl_n() * 2
    }
}
struct FlDog { v: i64 }
struct FlCat { v: i64 }
impl FlN for FlDog {
    fn fl_n(&self) -> i64 { self.v }
}
impl FlN for FlCat {
    fn fl_n(&self) -> i64 { self.v + 1 }
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:65:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let o: &dyn FlN = if d() {
        &dog
    } else {
        &cat
    };
    let r = o.fl_n();
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:79:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let o: &dyn FlN = if d() {
        &dog
    } else {
        &cat
    };
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:93:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let o: &dyn FlN = if d() {
        &dog
    } else {
        &cat
    };
    let r = o.fl_n();
    sink(r);
}

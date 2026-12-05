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
struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:18:8 name");
        t(6);
        2
    }
}

// One generic function, compiled once per type it is called with: the call `x.name()` reaches Dog's impl or Cat's.
fn pick<T: Named>(x: &T) -> i32 {
    let _a = p("fixture.rs:26:4 pick");
    t(7);
    x.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:32:8 fixture");
    t(1);
    let a = pick(&Dog);
    let b = pick(&Cat);
    t(100 + a + b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlN {
    fn fl_n(&self) -> i64;
}
struct FlDog { v: i64 }
struct FlCat { v: i64 }
impl FlN for FlDog {
    fn fl_n(&self) -> i64 { self.v }
}
impl FlN for FlCat {
    fn fl_n(&self) -> i64 { self.v + 1 }
}
fn fl_get<T: FlN>(x: &T) -> i64 {
    let _a = p("fixture.rs:56:4 fl_get");
    x.fl_n()
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:61:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:75:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink(r);
}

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

struct Wrapper<T> {
    item: T,
}

impl<T: Named> Wrapper<T> {
    fn call(&self) -> i32 {
        let _a = p("fixture.rs:30:8 call");
        t(7);
        self.item.name()
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:37:8 fixture");
    t(1);
    let a = Wrapper { item: Dog }.call();
    let b = Wrapper { item: Cat }.call();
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
struct FlWrap<T> {
    t: T,
}
impl<T: FlN> FlWrap<T> {
    fn fl_get(&self) -> i64 {
        let _a = p("fixture.rs:65:8 FlWrap::fl_get");
        self.t.fl_n()
    }
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:71:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:87:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:103:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

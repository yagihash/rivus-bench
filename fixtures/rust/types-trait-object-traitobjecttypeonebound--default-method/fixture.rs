use crate::rt::{d, p, t};

trait Named {
    fn name(&self) -> i32;

    // The vtable of `dyn Named` has an entry for `speak` too: the one of the impl's type, with this body.
    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:7:8 speak");
        t(5);
        self.name()
    }
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:17:8 name");
        t(6);
        1
    }
}

struct Cat;

impl Named for Cat {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:27:8 name");
        t(7);
        2
    }
}

// Which impl runs is decided by `d()` at run time: the call through the trait object reaches `Dog`'s or `Cat`'s.
pub fn fixture() {
    let _a = p("fixture.rs:35:8 fixture");
    t(1);
    let x: Box<dyn Named> = if d() {
        Box::new(Dog)
    } else {
        Box::new(Cat)
    };
    let v = x.speak();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

trait FlN {
    fn fl_n(&self) -> i64;
    fn fl_dbl(&self) -> i64 {
        let _a = p("fixture.rs:54:8 FlN::fl_dbl");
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
    let _a = p("fixture.rs:68:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let o: Box<dyn FlN> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:82:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let o: Box<dyn FlN> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let o: Box<dyn FlN> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

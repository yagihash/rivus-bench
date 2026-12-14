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

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:54:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:60:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}
trait FlDbl { fn fl_dbl(self) -> Self; }
impl FlDbl for i64 {
    fn fl_dbl(self) -> i64 {
        let _a = p("fixture.rs:68:8 FlDbl::fl_dbl");
        self * 2
    }
}
impl FlDbl for String {
    fn fl_dbl(self) -> String {
        let _a = p("fixture.rs:74:8 FlDbl::fl_dbl");
        format!("{}{}", self, self)
    }
}

trait FlN<T: FlDbl> {
    fn fl_n(&self) -> T;
    fn fl_dbl(&self) -> T {
        let _a = p("fixture.rs:82:8 FlN::fl_dbl");
        let v = self.fl_n();
        v.fl_dbl()
    }
}
struct FlDog<T> { v: T }
struct FlCat<T> { v: T }
impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:91:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:97:8 FlCat::fl_n");
        let v = self.v.clone();
        v.fl_bump()
    }
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:104:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let o: Box<dyn FlN<i64>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:118:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let o: Box<dyn FlN<i64>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

pub fn flow_dog_impl_string() {
    let _a = p("fixture.rs:132:8 flow_dog_impl_string");
    let dog = FlDog { v: source_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink_string(r);
}

pub fn flow_cat_impl_string() {
    let _a = p("fixture.rs:146:8 flow_cat_impl_string");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: source_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:160:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let o: Box<dyn FlN<i64>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:174:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = source_string();
    let o: Box<dyn FlN<String>> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_dbl();
    sink_string(r);
}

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

// Which impl runs is decided by `d()` at run time: the call through the trait object reaches `Dog`'s or `Cat`'s.
pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let x: Box<dyn Named + Send> = if d() {
        Box::new(Dog)
    } else {
        Box::new(Cat)
    };
    let v = x.name();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlBump { fn fl_bump(self) -> Self; }
impl FlBump for i64 {
    fn fl_bump(self) -> i64 {
        let _a = p("fixture.rs:47:8 FlBump::fl_bump");
        self + 1
    }
}
impl FlBump for String {
    fn fl_bump(mut self) -> String {
        let _a = p("fixture.rs:53:8 FlBump::fl_bump");
        self.push('1');
        self
    }
}
trait FlDbl { fn fl_dbl(self) -> Self; }
impl FlDbl for i64 {
    fn fl_dbl(self) -> i64 {
        let _a = p("fixture.rs:61:8 FlDbl::fl_dbl");
        self * 2
    }
}
impl FlDbl for String {
    fn fl_dbl(self) -> String {
        let _a = p("fixture.rs:67:8 FlDbl::fl_dbl");
        format!("{}{}", self, self)
    }
}

trait FlN<T: FlDbl> {
    fn fl_n(&self) -> T;
    fn fl_dbl(&self) -> T {
        let _a = p("fixture.rs:75:8 FlN::fl_dbl");
        let v = self.fl_n();
        v.fl_dbl()
    }
}
struct FlDog<T> { v: T }
struct FlCat<T> { v: T }
impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:84:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
    fn fl_n(&self) -> T {
        let _a = p("fixture.rs:90:8 FlCat::fl_n");
        let v = self.v.clone();
        v.fl_bump()
    }
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:97:8 flow_dog_impl");
    let dog = FlDog { v: source() };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let o: Box<dyn FlN<i64> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink(r);
}

pub fn flow_cat_impl() {
    let _a = p("fixture.rs:111:8 flow_cat_impl");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: source() };
    let u: i64 = 30;
    let o: Box<dyn FlN<i64> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink(r);
}

pub fn flow_dog_impl_string() {
    let _a = p("fixture.rs:125:8 flow_dog_impl_string");
    let dog = FlDog { v: source_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_cat_impl_string() {
    let _a = p("fixture.rs:139:8 flow_cat_impl_string");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: source_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:153:8 ctrl_1");
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = source();
    let o: Box<dyn FlN<i64> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:167:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = source_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

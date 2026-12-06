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

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:52:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:58:8 acc");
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
        let _a = p("fixture.rs:71:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<V: Acc + Clone> FlN for FlCat<V> {
    type Out = V;
    fn fl_n(&self) -> V {
        let _a = p("fixture.rs:78:8 FlCat::fl_n");
        self.v.acc(&self.v)
    }
}
struct FlWrap<T> {
    t: T,
}
impl<T: FlN> FlWrap<T> {
    fn fl_get(&self) -> T::Out {
        let _a = p("fixture.rs:87:8 FlWrap::fl_get");
        self.t.fl_n()
    }
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:93:8 flow_dog_impl");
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
    let _a = p("fixture.rs:109:8 flow_cat_impl");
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

pub fn flow_dog_impl_string() {
    let _a = p("fixture.rs:125:8 flow_dog_impl_string");
    let dog = FlDog { v: source_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink_string(r);
}

pub fn flow_cat_impl_string() {
    let _a = p("fixture.rs:141:8 flow_cat_impl_string");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: source_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:157:8 ctrl_1");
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

pub fn ctrl_2() {
    let _a = p("fixture.rs:173:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = source_string();
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink_string(r);
}

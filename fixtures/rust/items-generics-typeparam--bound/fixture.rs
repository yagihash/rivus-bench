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

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:47:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:53:8 acc");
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
        let _a = p("fixture.rs:66:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<V: Acc + Clone> FlN for FlCat<V> {
    type Out = V;
    fn fl_n(&self) -> V {
        let _a = p("fixture.rs:73:8 FlCat::fl_n");
        self.v.acc(&self.v)
    }
}
fn fl_get<T: FlN>(x: &T) -> T::Out {
    let _a = p("fixture.rs:78:4 fl_get");
    x.fl_n()
}

pub fn flow_dog_impl() {
    let _a = p("fixture.rs:83:8 flow_dog_impl");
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
    let _a = p("fixture.rs:97:8 flow_cat_impl");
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

pub fn flow_dog_impl_string() {
    let _a = p("fixture.rs:111:8 flow_dog_impl_string");
    let dog = FlDog { v: source_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink_string(r);
}

pub fn flow_cat_impl_string() {
    let _a = p("fixture.rs:125:8 flow_cat_impl_string");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: source_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:139:8 ctrl_1");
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

pub fn ctrl_2() {
    let _a = p("fixture.rs:153:8 ctrl_2");
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = source_string();
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink_string(r);
}

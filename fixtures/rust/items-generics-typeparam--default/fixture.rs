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

// `Holder` alone is `Holder<Dog>`: the default of the type parameter.
struct Holder<T = Dog> {
    item: T,
}

impl Holder {
    fn call(&self) -> i32 {
        let _a = p("fixture.rs:22:8 call");
        t(7);
        self.item.name()
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:29:8 fixture");
    t(1);
    let h: Holder = Holder { item: Dog };
    let v = h.call();
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:44:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:50:8 acc");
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
        let _a = p("fixture.rs:63:8 FlDog::fl_n");
        self.v.clone()
    }
}
impl<V: Acc + Clone> FlN for FlCat<V> {
    type Out = V;
    fn fl_n(&self) -> V {
        let _a = p("fixture.rs:70:8 FlCat::fl_n");
        self.v.acc(&self.v)
    }
}
struct FlHolder<V, T = FlDog<V>> {
    t: T,
    p: std::marker::PhantomData<V>,
}

pub fn flow_field() {
    let _a = p("fixture.rs:80:8 flow_field");
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: source() }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn flow_field_string() {
    let _a = p("fixture.rs:88:8 flow_field_string");
    let h: FlHolder<String> = FlHolder { t: FlDog { v: source_string() }, p: std::marker::PhantomData };
    let u: String = "c20".to_string();
    let r = h.t.fl_n();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = source();
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:104:8 ctrl_2");
    let h: FlHolder<String> = FlHolder { t: FlDog { v: "c10".to_string() }, p: std::marker::PhantomData };
    let u: String = source_string();
    let r = h.t.fl_n();
    sink_string(r);
}

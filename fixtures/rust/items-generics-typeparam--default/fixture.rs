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
struct FlHolder<T = FlDog> {
    t: T,
}

pub fn flow_field() {
    let _a = p("fixture.rs:57:8 flow_field");
    let h: FlHolder = FlHolder { t: FlDog { v: source() } };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:65:8 ctrl_1");
    let h: FlHolder = FlHolder { t: FlDog { v: 10 } };
    let u: i64 = source();
    let r = h.t.fl_n();
    sink(r);
}

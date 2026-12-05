use crate::rt::{d, p, t};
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

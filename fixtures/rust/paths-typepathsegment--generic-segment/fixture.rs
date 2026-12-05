use crate::rt::{p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(5);
        1
    }
}

struct Wrapper<T> {
    item: T,
}

impl<T: Named> Wrapper<T> {
    fn call(&self) -> i32 {
        let _a = p("fixture.rs:22:8 call");
        t(6);
        self.item.name()
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:29:8 fixture");
    t(1);
    let w: Wrapper::<Dog> = Wrapper { item: Dog };
    let v = w.call();
    t(100 + v);
    t(9);
}

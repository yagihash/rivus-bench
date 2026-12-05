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

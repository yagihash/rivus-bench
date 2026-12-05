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

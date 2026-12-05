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

fn pick<T: Named>(x: &T) -> i32 {
    let _a = p("fixture.rs:16:4 pick");
    t(6);
    x.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let v = pick::<Dog>(&Dog);
    t(100 + v);
    t(9);
}

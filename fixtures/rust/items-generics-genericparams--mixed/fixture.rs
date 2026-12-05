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

// A lifetime, a type and a const parameter, in this order.
fn run<'a, T: Named, const N: usize>(x: &'a T) -> i32 {
    let _a = p("fixture.rs:17:4 run");
    t(7);
    x.name() + N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let v = run::<Dog, 10>(&Dog);
    t(100 + v);
    t(9);
}

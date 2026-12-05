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

fn len<const N: usize>(_a: [i32; N]) -> i32 {
    let _a = p("fixture.rs:16:4 len");
    t(6);
    N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let v = len::<3>([1, 2, 3]);
    t(100 + v);
    t(9);
}

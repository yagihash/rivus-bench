use crate::rt::{d, p, t};

fn len<const N: usize>(_a: [i32; N]) -> i32 {
    let _a = p("fixture.rs:3:4 len");
    t(7);
    N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    let v = len([1, 2, 3]);
    t(100 + v);
    t(9);
}

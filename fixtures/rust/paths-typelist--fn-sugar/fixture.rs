use crate::rt::{p, t};

fn add(a: i32, b: i32) -> i32 {
    let _a = p("fixture.rs:3:4 add");
    t(5);
    a + b
}

// `Fn(i32, i32) -> i32` is a path with a parenthesized list of argument types.
fn apply<F: Fn(i32, i32) -> i32>(f: F) -> i32 {
    let _a = p("fixture.rs:10:4 apply");
    t(6);
    f(1, 2)
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let v = apply(add);
    t(100 + v);
    t(9);
}

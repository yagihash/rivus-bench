use crate::rt::{p, t};

struct W(i32);

enum E {
    V(i32),
}

fn one() -> i32 {
    let _a = p("fixture.rs:9:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:15:4 two");
    t(7);
    2
}

fn double(x: i32) -> i32 {
    let _a = p("fixture.rs:21:4 double");
    t(6);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    // A tuple struct and an enum variant are built by a call-shaped expression; it calls no function of the fixture, only its argument does.
    let w = W(
        one(),
    );
    let e = E::V(
        two(),
    );
    let E::V(x) = e;
    t(100 + w.0 * 10 + x);
    t(9);
}

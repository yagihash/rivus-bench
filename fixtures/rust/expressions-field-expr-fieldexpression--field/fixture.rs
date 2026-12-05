use crate::rt::{d, p, t};

struct Inner {
    y: i32,
}

struct Outer {
    x: i32,
    inner: Inner,
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut o = Outer { x: 1, inner: Inner { y: 2 } };
    if d() {
        o.inner.y = 5;
    }
    // A field of a field; reading a field calls nothing.
    let v = o.x + o.inner.y;
    t(100 + v);
    t(9);
}

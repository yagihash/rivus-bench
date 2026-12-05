use crate::rt::{d, p, t};
use std::ops::Deref;

struct Inner {
    y: i32,
}

// W derefs to Inner: `w.y` is a field of Inner, reached by calling deref (an implicit call).
struct W {
    inner: Inner,
}

impl Deref for W {
    type Target = Inner;
    fn deref(&self) -> &Inner {
        let _a = p("fixture.rs:15:8 deref");
        t(6);
        &self.inner
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let mut w = W { inner: Inner { y: 2 } };
    if d() {
        w.inner.y = 5;
    }
    let v = w.y;
    t(100 + v);
    t(9);
}

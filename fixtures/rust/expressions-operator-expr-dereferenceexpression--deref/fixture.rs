use crate::rt::{d, p, t};

// A smart pointer of the fixture: `*w` calls the method of std::ops::Deref that the fixture implements,
// an implicit call.
struct W {
    v: i32,
}

impl std::ops::Deref for W {
    type Target = i32;
    fn deref(&self) -> &i32 {
        let _a = p("fixture.rs:11:8 deref");
        t(6);
        &self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let w = W { v: 6 };
    let v = *w;
    t(100 + v);
    t(9);
}

use crate::rt::{d, p, t};

// A smart pointer of the fixture: `*w` calls the method of std::ops::DerefMut (and Deref, which it needs) that the fixture implements,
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

impl std::ops::DerefMut for W {
    fn deref_mut(&mut self) -> &mut i32 {
        let _a = p("fixture.rs:19:8 deref_mut");
        t(7);
        &mut self.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let mut w = W { v: 6 };
    *w = 7;
    t(100 + w.v);
    t(9);
}

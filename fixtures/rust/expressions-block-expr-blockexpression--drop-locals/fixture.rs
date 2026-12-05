use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops (the calls of `drop` are made by the compiler, at the end of the scope).
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    {
        // The locals of a block are dropped in the reverse order of their declaration.
        let x = D { id: 11 };
        let _b = D { id: 12 };
        let _c = D { id: 13 };
        t(2);
    }
    t(9);
}

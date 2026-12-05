use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

fn make(id: i32) -> D {
    let _a = p("fixture.rs:16:4 make");
    D { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    // `_` binds nothing: the value is a temporary of the statement and is dropped at its end.
    let _ = make(11);
    t(2);
    t(9);
}

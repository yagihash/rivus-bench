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

impl D {
    fn get(&self, ok: bool) -> Option<i32> {
        let _a = p("fixture.rs:17:8 get");
        if ok { Some(self.id) } else { None }
    }
}

// Edition 2024: the temporary of the tail expression is dropped before the locals of the block (in 2021 after them).
fn tail() -> Option<i32> {
    let _a = p("fixture.rs:24:4 tail");
    t(5);
    let _l = D { id: 12 };
    (D { id: 11 }).get(d())
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    tail();
    t(9);
}

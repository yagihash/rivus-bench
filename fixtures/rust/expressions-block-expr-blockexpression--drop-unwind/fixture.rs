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

// The value is dropped while the panic unwinds the function.
fn risky() {
    let _a = p("fixture.rs:17:4 risky");
    let _g = D { id: 11 };
    t(2);
    if d() {
        panic!("unwinding");
    }
    t(3);
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    risky();
    t(9);
}

use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

fn make(id: i32) -> D {
    let _a = p("fixture.rs:15:4 make");
    D { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    // With `;` the value of the expression is dropped at the end of the statement.
    make(11);
    t(2);
    if d() {
        make(12);
        t(3);
    }
    t(9);
}

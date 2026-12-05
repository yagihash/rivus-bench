use crate::rt::{d, p, t};

// A value of the fixture with its own `Drop`: the mark in `drop` is the id of the part that is dropped.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

// The parameter is a plain pattern, a tuple that is taken apart: `a` and `b` are the parts of the argument. They are dropped when the function ends,
// the last binding first, so the drop order of the parts shows in the truth.
fn take((a, b): (D, D), pick: bool) {
    let _a = p("fixture.rs:17:4 take");
    t(2);
    if pick {
        t(a.id);
    } else {
        t(b.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    take((D { id: 11 }, D { id: 12 }), d());
    t(9);
}


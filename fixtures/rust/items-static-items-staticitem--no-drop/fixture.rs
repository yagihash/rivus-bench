use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:7:8 drop");
        t(self.0);
    }
}

// A static lives for the whole run and is never dropped: no mark of `drop` ever comes from it.
static HELD: D = D(11);

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    if d() {
        t(HELD.0);
    }
    t(9);
}

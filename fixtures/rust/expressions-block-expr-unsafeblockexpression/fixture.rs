use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 7;
    }
    // Reading through a raw pointer is allowed only in an unsafe block. It calls nothing.
    let ptr = &raw const x;
    let v = unsafe { *ptr };
    t(100 + v);
    t(9);
}

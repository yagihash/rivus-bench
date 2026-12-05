use crate::rt::{d, p, t};

// A `static mut` is read and written in `unsafe` code; the accesses copy the value (a reference to it is an error in edition 2024).
static mut COUNT: i32 = 0;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    unsafe {
        COUNT += 1;
    }
    if d() {
        unsafe {
            COUNT += 10;
        }
    }
    t(100 + unsafe { COUNT });
    t(9);
}

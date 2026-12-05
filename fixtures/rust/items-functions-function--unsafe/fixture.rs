use crate::rt::{d, p, t};

// An `unsafe fn` is called from an `unsafe` block; its own body needs a block for the unsafe operation (edition 2024).
unsafe fn read(ptr: *const i32) -> i32 {
    let _a = p("fixture.rs:4:11 read");
    t(2);
    unsafe { *ptr }
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let v = unsafe { read(&x) };
    t(100 + v);
    t(9);
}

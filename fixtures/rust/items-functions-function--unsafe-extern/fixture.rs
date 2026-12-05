use crate::rt::{d, p, t};

// All the qualifiers that a function of the fixture can have together, `unsafe extern "C" fn`.
unsafe extern "C"
fn read(ptr: *const i32) -> i32 {
    let _a = p("fixture.rs:5:4 read");
    t(2);
    unsafe { *ptr }
}

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let v = unsafe { read(&x) };
    t(100 + v);
    t(9);
}

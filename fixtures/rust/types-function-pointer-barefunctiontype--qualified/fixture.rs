use crate::rt::{d, p, t};

// A function pointer type with the qualifiers of a function and named parameters. The function item is coerced to it (a safe `extern "C"` fn
// to an unsafe one), and the call is `unsafe`.
extern "C"
fn twice(x: i32) -> i32 {
    let _a = p("fixture.rs:6:4 twice");
    t(2);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let f: unsafe extern "C" fn(x: i32) -> i32 = twice;
    if d() {
        t(3);
    }
    let y = unsafe { f(10) };
    t(100 + y);
    t(9);
}

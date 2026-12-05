use crate::rt::{d, p, t};

// The type of a C variadic function. Rust cannot define one on stable, so the fixture only names the type: a pointer of it is never made or called.
type Printf = unsafe extern "C" fn(*const u8, ...) -> i32;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    let none: Option<Printf> = None;
    if none.is_none() && d() {
        t(2);
    }
    t(9);
}

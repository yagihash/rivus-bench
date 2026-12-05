use crate::rt::{d, p, t};

// Parameters, a return type and a call that passes arguments.
fn add(a: i32, b: i32) -> i32 {
    let _a = p("fixture.rs:4:4 add");
    t(2);
    a + b
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let s = add(x, 2);
    t(100 + s);
    t(9);
}

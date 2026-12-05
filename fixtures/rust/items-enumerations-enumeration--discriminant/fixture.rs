use crate::rt::{d, p, t};

// A discriminant is a constant, the value of a variant cast to an integer; without one it counts up from the one before.
#[derive(Clone, Copy)]
enum Level {
    Low = 3,
    Mid,
    High = 10,
}

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let mut l = Level::Low;
    if d() {
        l = Level::Mid;
    }
    t(100 + l as i32);
    t(200 + Level::High as i32);
    t(9);
}

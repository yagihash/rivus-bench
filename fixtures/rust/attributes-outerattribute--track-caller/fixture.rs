use crate::rt::{d, p, t};

// `#[track_caller]` makes `Location::caller()` (and the location of a panic) the place where the function was called, not a place in the function. The
// function runs the same and the backtrace still has the same frames, so the calls of the truth are not moved; what changes is a value that the
// function reads, here the line, which the fixture records as a mark: the number is the line of the call in `fixture.rs`.
#[track_caller]
fn tracked() -> i32 {
    let _a = p("fixture.rs:7:4 tracked");
    let at = std::panic::Location::caller();
    at.line() as i32
}

fn plain() -> i32 {
    let _a = p("fixture.rs:13:4 plain");
    let at = std::panic::Location::caller();
    at.line() as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    let a = tracked();
    t(a);
    let b = plain();
    t(b);
    if d() {
        t(a - b);
    }
    t(9);
}

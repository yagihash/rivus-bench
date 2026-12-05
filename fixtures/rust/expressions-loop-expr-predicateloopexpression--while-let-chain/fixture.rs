use crate::rt::{d, p, t};

// A function of the fixture that the last condition calls: it is a call made while the condition is being tested.
fn f(x: i32) -> Result<i32, i32> {
    let _a = p("fixture.rs:4:4 f");
    if d() {
        return Ok(x);
    }
    Err(x)
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    // Each condition of the chain ends the loop once: `cur` is None, `d()` is false, or `f` gives Err. The body advances `cur` and ends
    // the sequence at 2, so the loop is bounded. (The conditions are on one line: the checks want the `{` on the loop line.)
    let mut cur = Some(1);
    while let Some(x) = cur && d() && let Ok(y) = f(x) {
        t(2);
        if y < 2 {
            cur = Some(y + 1);
        } else {
            cur = None;
        }
    }
    t(9);
}

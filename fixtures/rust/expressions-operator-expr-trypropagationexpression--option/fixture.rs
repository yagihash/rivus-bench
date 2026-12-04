use crate::rt::{d, p, t};

// `?` on an Option returns None from run. The conversion is std's FromResidual, which is no
// function of the fixture: it is not a call in the truth.
fn step() -> Option<u32> {
    let _a = p("fixture.rs:5:4 step");
    t(11);
    if d() {
        t(12);
        return None;
    }
    Some(1)
}

fn run() -> Option<u32> {
    let _a = p("fixture.rs:15:4 run");
    t(13);
    let v = step()?;
    t(14);
    Some(v)
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let r = run();
    if r.is_some() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

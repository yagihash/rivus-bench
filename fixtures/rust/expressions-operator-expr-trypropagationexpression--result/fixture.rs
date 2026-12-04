use crate::rt::{d, p, t};

// Two error types of the fixture: `?` converts the error of step into High with From::from.
// A std conversion (the identity From<T> for T, From<io::Error>, ...) is no function of the fixture,
// so the probe could not see it; this impl is the call the truth records.
struct Low;
struct High;

impl From<Low> for High {
    fn from(_e: Low) -> High {
        let _a = p("fixture.rs:10:8 from");
        t(10);
        High
    }
}

fn step() -> Result<u32, Low> {
    let _a = p("fixture.rs:17:4 step");
    t(11);
    if d() {
        t(12);
        return Err(Low);
    }
    Ok(1)
}

fn run() -> Result<u32, High> {
    let _a = p("fixture.rs:27:4 run");
    t(13);
    let v = step()?;
    t(14);
    Ok(v)
}

pub fn fixture() {
    let _a = p("fixture.rs:35:8 fixture");
    t(1);
    let r = run();
    if r.is_ok() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

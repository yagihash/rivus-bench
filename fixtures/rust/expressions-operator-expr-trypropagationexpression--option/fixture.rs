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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_try_some() {
    let _a = p("fixture.rs:39:8 flow_try_some");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:41:8 conv");
        let v = o?;
        *w = 5;
        Some(v)
    }
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(source())
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => v + w,
        None => w,
    };
    sink(out);
}

pub fn flow_try_none() {
    let _a = p("fixture.rs:62:8 flow_try_none");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:64:8 conv");
        let v = o?;
        *w = 5;
        Some(v)
    }
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(10)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => v + w,
        None => w,
    };
    sink(out);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:85:8 ctrl_1");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:87:8 conv");
        let v = o?;
        *w = 5;
        Some(v)
    }
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(10)
    };
    let mut w: i64 = 0;
    let _u: i64 = source();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => v + w,
        None => w,
    };
    sink(out);
}

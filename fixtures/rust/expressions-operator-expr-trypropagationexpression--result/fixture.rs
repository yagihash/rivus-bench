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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlErr(i64);

impl From<i64> for FlErr {
    fn from(e: i64) -> FlErr {
        let _a = p("fixture.rs:54:8 from");
        FlErr(e)
    }
}

pub fn flow_try_ok() {
    let _a = p("fixture.rs:60:8 flow_try_ok");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr> {
        let _a = p("fixture.rs:62:8 conv");
        let v = r?;
        *w = 5;
        Ok(v)
    }
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(20)
    } else {
        Ok(source())
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => v + w,
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_err() {
    let _a = p("fixture.rs:83:8 flow_try_err");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr> {
        let _a = p("fixture.rs:85:8 conv");
        let v = r?;
        *w = 5;
        Ok(v)
    }
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(source())
    } else {
        Ok(10)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => v + w,
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_early_return() {
    let _a = p("fixture.rs:106:8 flow_try_early_return");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr> {
        let _a = p("fixture.rs:108:8 conv");
        let v = r?;
        *w = 5;
        Ok(v)
    }
    let r: Result<i64, i64> = if d() || source() < 0 {
        Err(20)
    } else {
        Ok(10)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => v + w,
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:129:8 ctrl_1");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr> {
        let _a = p("fixture.rs:131:8 conv");
        let v = r?;
        *w = 5;
        Ok(v)
    }
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(20)
    } else {
        Ok(10)
    };
    let mut w: i64 = 0;
    let _u: i64 = source();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => v + w,
        Err(e) => e.0,
    };
    sink(out);
}

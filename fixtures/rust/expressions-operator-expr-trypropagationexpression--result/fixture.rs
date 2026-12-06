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

use crate::rt::{sink, sink_string, source, source_string};

struct FlErr<T>(T);

impl<T> From<T> for FlErr<T> {
    fn from(e: T) -> FlErr<T> {
        let _a = p("fixture.rs:54:8 from");
        FlErr(e)
    }
}

pub fn flow_try_ok() {
    let _a = p("fixture.rs:60:8 flow_try_ok");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:62:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = source();
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_err() {
    let _a = p("fixture.rs:85:8 flow_try_err");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:87:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = source();
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_early_return() {
    let _a = p("fixture.rs:110:8 flow_try_early_return");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:112:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || source() < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_ok_string() {
    let _a = p("fixture.rs:135:8 flow_try_ok_string");
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:137:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = source_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn flow_try_err_string() {
    let _a = p("fixture.rs:160:8 flow_try_err_string");
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:162:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = source_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn flow_try_early_return_string() {
    let _a = p("fixture.rs:185:8 flow_try_early_return_string");
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:187:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || source() < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:210:8 ctrl_1");
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:212:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = source();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:235:8 ctrl_2");
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:237:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = source_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

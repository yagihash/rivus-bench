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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_try_some() {
    let _a = p("fixture.rs:39:8 flow_try_some");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:41:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = source();
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none() {
    let _a = p("fixture.rs:63:8 flow_try_none");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:65:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_string() {
    let _a = p("fixture.rs:87:8 flow_try_some_string");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:89:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = source_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_none_string() {
    let _a = p("fixture.rs:111:8 flow_try_none_string");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:113:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:135:8 ctrl_1");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:137:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = source();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:159:8 ctrl_2");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:161:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = source_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

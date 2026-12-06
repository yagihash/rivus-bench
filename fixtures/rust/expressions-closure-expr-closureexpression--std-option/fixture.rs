use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Option::map runs the closure for Some, unwrap_or_else for None; d() chooses which one the Option is.
    let o = if d() { Some(2) } else { None };
    let m = o.map(|x| {
        let _a = p("fixture.rs:8:19 closure");
        t(2);
        x + 1
    });
    let u = o.unwrap_or_else(|| {
        let _a = p("fixture.rs:13:30 closure");
        t(3);
        7
    });
    t(100 + u);
    t(200 + m.unwrap_or(0));
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_map_arg() {
    let _a = p("fixture.rs:27:8 flow_map_arg");
    let a: i64 = source();
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:36:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:40:30 closure");
        20
    });
    sink(r);
}

pub fn flow_else_result() {
    let _a = p("fixture.rs:47:8 flow_else_result");
    let a: i64 = 10;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:56:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:60:30 closure");
        source()
    });
    sink(r);
}

pub fn flow_map_arg_string() {
    let _a = p("fixture.rs:67:8 flow_map_arg_string");
    let a: String = source_string();
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:76:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:80:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_else_result_string() {
    let _a = p("fixture.rs:87:8 flow_else_result_string");
    let a: String = "c10".to_string();
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:96:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:100:30 closure");
        source_string()
    });
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:107:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:116:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:120:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:127:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:136:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:140:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

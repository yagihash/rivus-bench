use crate::rt::{d, p, t};

const C: i32 = 5;
static S: i32 = 6;

struct K;

impl K {
    const V: i32 = 7;

    fn make() -> i32 {
        let _a = p("fixture.rs:11:8 make");
        t(5);
        8
    }
}

fn one() -> i32 {
    let _a = p("fixture.rs:18:4 one");
    t(6);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 2;
    }
    // A path names a local variable, a constant, a static, an associated constant or std's (`u8::MAX`); a function item is a value
    // too, and `K::make()` is a call through a path.
    let f: fn() -> i32 = one;
    let _ = f;
    let v = x + C + S + K::V + K::make() + u8::MAX as i32;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_local() {
    let _a = p("fixture.rs:44:8 flow_local");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = source();
    let _k = 20;
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn flow_static() {
    let _a = p("fixture.rs:60:8 flow_static");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = 10;
    let _k = 20;
    let c: i64 = source();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn flow_local_string() {
    let _a = p("fixture.rs:76:8 flow_local_string");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = source_string();
    let _k = "c20".to_string();
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

pub fn flow_static_string() {
    let _a = p("fixture.rs:92:8 flow_static_string");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = "c10".to_string();
    let _k = "c20".to_string();
    let c: String = source_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:108:8 ctrl_1");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = 10;
    let _k = source();
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:124:8 ctrl_2");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = "c10".to_string();
    let _k = source_string();
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

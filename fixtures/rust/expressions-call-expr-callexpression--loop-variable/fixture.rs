use crate::rt::{p, t};

struct W(i32);

enum E {
    V(i32),
}

fn one() -> i32 {
    let _a = p("fixture.rs:9:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:15:4 two");
    t(7);
    2
}

fn double(x: i32) -> i32 {
    let _a = p("fixture.rs:21:4 double");
    t(6);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    // The loop variable holds a function pointer; the call through it is written as a call.
    let fs: [fn(i32) -> i32; 1] = [double];
    let mut v = 0;
    for f in fs {
        v = f(
            one(),
        );
    }
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn ov_first<T>(a: T, _b: T) -> T {
    let _a = p("fixture.rs:46:4 ov_first");
    a
}

pub fn flow_arg() {
    let _a = p("fixture.rs:51:8 flow_arg");
    let a: i64 = source();
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:63:8 flow_arg_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:75:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:87:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}

use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the call of `drop` is made by the compiler when the value goes out
// of scope. The mark in `drop` is the one the value is made with, so the marks of the run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let x = D { id: 11 };
    if d() {
        let _b = D { id: 12 };
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_field() {
    let _a = p("fixture.rs:31:8 flow_field");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:35:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: source() };
}

pub fn flow_field_string() {
    let _a = p("fixture.rs:45:8 flow_field_string");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:49:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: source_string() };
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:59:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:63:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = source();
    let x = FlD { v: 10 };
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:73:8 ctrl_2");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:77:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = source_string();
    let x = FlD { v: "c10".to_string() };
}

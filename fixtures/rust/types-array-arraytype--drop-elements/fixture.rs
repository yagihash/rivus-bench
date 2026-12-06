use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:8:8 drop");
        t(self.0);
    }
}

// The elements of an array are dropped in the order of their index, whatever the order they were made in.
pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let first = D(11);
    let second = D(12);
    let _arr: [D; 2] = [first, second];
    t(2);
    if d() {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_elem_first() {
    let _a = p("fixture.rs:32:8 flow_elem_first");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:36:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: source() };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn flow_elem_second() {
    let _a = p("fixture.rs:48:8 flow_elem_second");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:52:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: source() };
    let arr = [x, y];
}

pub fn flow_elem_first_string() {
    let _a = p("fixture.rs:64:8 flow_elem_first_string");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:68:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c30".to_string();
    let x = FlD { v: source_string() };
    let y = FlD { v: "c20".to_string() };
    let arr = [x, y];
}

pub fn flow_elem_second_string() {
    let _a = p("fixture.rs:80:8 flow_elem_second_string");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:84:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: source_string() };
    let arr = [x, y];
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:100:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = source();
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:112:8 ctrl_2");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:116:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = source_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let arr = [x, y];
}

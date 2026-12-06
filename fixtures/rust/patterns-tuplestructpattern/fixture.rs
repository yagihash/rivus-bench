use crate::rt::{d, p, t};

// A type with a Drop of the fixture: the call of its drop shows when a value goes out of scope, and so whether a pattern moved it.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(20);
    }
}

struct Wrapper(Noisy);

enum Shape {
    Circle(u8),
    Square(u8, u8),
    Empty,
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let mut s = Shape::Empty;
    if d() {
        s = Shape::Circle(1);
    }
    if d() {
        s = Shape::Square(2, 3);
    }
    // The variant decides the arm; the fields are bound in order.
    match s {
        Shape::Circle(r) => {
            t(2);
        }
        Shape::Square(w, h) => {
            t(3);
        }
        Shape::Empty => {
            t(4);
        }
    }
    // A tuple struct pattern on a struct cannot fail: `inner` moves out of the wrapper.
    let w = Wrapper(Noisy { n: 1 });
    let Wrapper(inner) = w;
    t(5);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct W<T>(T, T);

pub fn flow_struct_first() {
    let _a = p("fixture.rs:58:8 flow_struct_first");
    let a: i64 = source();
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = 30;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_struct_second() {
    let _a = p("fixture.rs:69:8 flow_struct_second");
    let a: i64 = 10;
    let b: i64 = source();
    let w = W(a, b);
    let _u: i64 = 30;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_struct_first_string() {
    let _a = p("fixture.rs:80:8 flow_struct_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = "c30".to_string();
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}

pub fn flow_struct_second_string() {
    let _a = p("fixture.rs:91:8 flow_struct_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let w = W(a, b);
    let _u: String = "c30".to_string();
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:102:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = source();
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:113:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = source_string();
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}

use crate::rt::{d, p, t};

// A type with a Drop of the fixture: where its drop runs shows whether a binding moved the value out of its owner. A binding
// by value moves it, so it is dropped at the end of the arm that owns the binding; `ref`, `ref mut` and the default binding
// mode through a reference only borrow it, so it is dropped with its owner, at the end of fixture.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:11:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    // `x` binds by value: the payload moves into the arm, and is dropped where the arm ends.
    match s {
        Some(x) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(4);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_move_bind() {
    let _a = p("fixture.rs:41:8 flow_move_bind");
    let a: i64 = source();
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_move_none() {
    let _a = p("fixture.rs:57:8 flow_move_none");
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_move_bind_string() {
    let _a = p("fixture.rs:73:8 flow_move_bind_string");
    let a: String = source_string();
    let o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let x: String = match o {
        Some(v) => v,
        None => "c20".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn flow_move_none_string() {
    let _a = p("fixture.rs:89:8 flow_move_none_string");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let x: String = match o {
        Some(v) => v,
        None => source_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:105:8 ctrl_1");
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:121:8 ctrl_2");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let x: String = match o {
        Some(v) => v,
        None => "c20".to_string(),
    };
    let _u: String = source_string();
    sink_string(x);
}

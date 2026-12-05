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
    // `whole @ Some(_)` binds the whole value by move and also matches the sub-pattern (which binds nothing).
    match s {
        whole @ Some(_) => {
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

use crate::rt::{sink, source};

pub fn flow_at_whole() {
    let _a = p("fixture.rs:41:8 flow_at_whole");
    let c: i64 = if d() {
        source()
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_at_miss() {
    let _a = p("fixture.rs:56:8 flow_at_miss");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:71:8 ctrl_1");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = source();
    sink(x);
}

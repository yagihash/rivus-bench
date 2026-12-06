use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

impl D {
    fn get(&self, ok: bool) -> Option<i32> {
        let _a = p("fixture.rs:17:8 get");
        if ok { Some(self.id) } else { None }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    // Each condition fails once. The temporary of a `let` is dropped before the `else` branch, or at the end of the block.
    if let Some(_a) = (D { id: 11 }).get(d())
        && d()
        && let Some(_b) = (D { id: 12 }).get(d())
    {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_chain_first() {
    let _a = p("fixture.rs:42:8 flow_chain_first");
    let o1: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_second() {
    let _a = p("fixture.rs:62:8 flow_chain_second");
    let o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_kept() {
    let _a = p("fixture.rs:82:8 flow_chain_kept");
    let o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:102:8 ctrl_1");
    let o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = source();
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

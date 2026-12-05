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

// `!` is the type of an expression that does not finish: the call below never returns to its caller, so the run ends in the panic, and the
// values that the function owns are dropped while it unwinds.
fn fail(x: i32) -> ! {
    let _a = p("fixture.rs:16:4 fail");
    t(3);
    let _held = D(21);
    panic!("never returns {x}");
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let _a = D(11);
    let n: i32 = if d() { fail(1) } else { 7 };
    t(100 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn fl_diverge() -> ! {
    let _a = p("fixture.rs:36:4 fl_diverge");
    panic!("fl_diverge");
}

pub fn flow_unwind_drop() {
    let _a = p("fixture.rs:41:8 flow_unwind_drop");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    let u: i64 = 20;
    let x = FlD { v: source() };
    fl_diverge();
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    let u: i64 = source();
    let x = FlD { v: 10 };
    fl_diverge();
}

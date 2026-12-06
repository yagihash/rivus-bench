use crate::rt::{d, p, t};
// The operator is % (the lexeme of the row's variant). On a type of the fixture the operator calls the method of
// std::ops::Rem that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::Rem for P {
    type Output = P;
    fn rem(self, o: P) -> P {
        let _a = p("fixture.rs:10:8 rem");
        t(6);
        P { v: self.v % o.v }
    }
}

// On u8 the operator is built in: no function of the fixture is called by it, apart from the call that is the right
// operand, so that a run shows that the operands are evaluated left to right. The left operand is 255 or 6: `+` and `*`
// overflow on 255, which panics in a debug build (the panic is an end of the run, and of the call of fixture).
fn right() -> u8 {
    let _a = p("fixture.rs:20:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let l = P { v: 6 };
    let r = P { v: 2 };
    let _q = l % r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    let r = a %
        right();
    t(100 + r as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvW(i64);

impl std::ops::Rem for OvW {
    type Output = OvW;
    fn rem(self, o: OvW) -> OvW {
        let _a = p("fixture.rs:50:8 rem");
        OvW(self.0 % o.0)
    }
}

pub fn flow_left() {
    let _a = p("fixture.rs:56:8 flow_left");
    let a: i64 = source();
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_right() {
    let _a = p("fixture.rs:70:8 flow_right");
    let a: i64 = 10;
    let b: i64 = (source() & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_ovl_left() {
    let _a = p("fixture.rs:84:8 flow_ovl_left");
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = source();
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_ovl_right() {
    let _a = p("fixture.rs:98:8 flow_ovl_right");
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (source() & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:112:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = source();
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

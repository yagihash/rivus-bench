use crate::rt::{d, p, t};
// The operator is %= (the lexeme of the row's variant). On a type of the fixture it calls the method of
// std::ops::RemAssign that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::RemAssign for P {
    fn rem_assign(&mut self, o: P) {
        let _a = p("fixture.rs:9:8 rem_assign");
        t(6);
        self.v %= o.v;
    }
}

// On u8 the operator is built in: no function of the fixture is called by it, apart from the call that is the right
// operand. The left operand is 255 or 6: `+=` and `*=` overflow on 255, which panics in a debug build.
fn right() -> u8 {
    let _a = p("fixture.rs:18:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut l = P { v: 6 };
    let r = P { v: 2 };
    l %= r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    a %=
        right();
    t(100 + a as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvA(i64);

impl std::ops::RemAssign for OvA {
    fn rem_assign(&mut self, o: OvA) {
        let _a = p("fixture.rs:47:8 rem_assign");
        self.0 %= o.0;
    }
}

pub fn flow_left() {
    let _a = p("fixture.rs:53:8 flow_left");
    let mut x: i64 = source();
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_right() {
    let _a = p("fixture.rs:67:8 flow_right");
    let mut x: i64 = 10;
    let y: i64 = (source() & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_ovl_left() {
    let _a = p("fixture.rs:81:8 flow_ovl_left");
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = source();
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_ovl_right() {
    let _a = p("fixture.rs:95:8 flow_ovl_right");
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (source() & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:109:8 ctrl_1");
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = source();
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

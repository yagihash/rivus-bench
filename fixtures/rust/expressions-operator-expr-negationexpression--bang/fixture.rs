use crate::rt::{d, p, t};

// On a type of the fixture the operator calls the method of std::ops::Not that the fixture implements: an
// implicit call. On integers and bool it is built in and calls nothing of the fixture.
struct P {
    v: i32,
}

impl std::ops::Not for P {
    type Output = P;
    fn not(self) -> P {
        let _a = p("fixture.rs:11:8 not");
        t(6);
        P { v: 1 - self.v }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let l = P { v: 0 };
    let _q = !l;
    let mut a = false;
    if d() {
        a = true;
    }
    if !a {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct OvN(i64);

impl std::ops::Not for OvN {
    type Output = OvN;
    fn not(self) -> OvN {
        let _a = p("fixture.rs:43:8 not");
        OvN(!self.0)
    }
}

pub fn flow_operand() {
    let _a = p("fixture.rs:49:8 flow_operand");
    let a: i64 = source();
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    sink(r ^ q.0);
}

pub fn flow_ovl_operand() {
    let _a = p("fixture.rs:60:8 flow_ovl_operand");
    let a: i64 = 10;
    let _k = 20;
    let r = !a;
    let c: i64 = source();
    let w = OvN(c);
    let q = !w;
    sink(r ^ q.0);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:71:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    sink(r ^ q.0);
}

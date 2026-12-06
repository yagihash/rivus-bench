use crate::rt::{d, p, t};
// The operator is + (the lexeme of the row's variant). On a type of the fixture the operator calls the method of
// std::ops::Add that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::Add for P {
    type Output = P;
    fn add(self, o: P) -> P {
        let _a = p("fixture.rs:10:8 add");
        t(6);
        P { v: self.v + o.v }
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
    let _q = l + r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    let r = a +
        right();
    t(100 + r as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait OvJ: Sized {
    fn plus(self, o: &Self) -> Self;
    fn join(self, o: Self) -> Self;
}

impl OvJ for i64 {
    fn plus(self, o: &i64) -> i64 {
        let _a = p("fixture.rs:52:8 plus");
        self + o
    }

    fn join(self, o: i64) -> i64 {
        let _a = p("fixture.rs:57:8 join");
        self ^ o
    }
}

impl OvJ for String {
    fn plus(self, o: &String) -> String {
        let _a = p("fixture.rs:64:8 plus");
        self + o
    }

    fn join(self, o: String) -> String {
        let _a = p("fixture.rs:69:8 join");
        self + &o
    }
}

struct OvW<T>(T);

impl<T: OvJ> std::ops::Add for OvW<T> {
    type Output = OvW<T>;
    fn add(self, o: OvW<T>) -> OvW<T> {
        let _a = p("fixture.rs:79:8 add");
        let v = self.0.plus(&o.0);
        OvW(v)
    }
}

pub fn flow_left() {
    let _a = p("fixture.rs:86:8 flow_left");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn flow_right() {
    let _a = p("fixture.rs:101:8 flow_right");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn flow_ovl_left() {
    let _a = p("fixture.rs:116:8 flow_ovl_left");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = 30;
    let r = a + &b;
    let d: i64 = source();
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn flow_ovl_right() {
    let _a = p("fixture.rs:131:8 flow_ovl_right");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = 30;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = source();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn flow_left_string() {
    let _a = p("fixture.rs:146:8 flow_left_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

pub fn flow_right_string() {
    let _a = p("fixture.rs:161:8 flow_right_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

pub fn flow_ovl_left_string() {
    let _a = p("fixture.rs:176:8 flow_ovl_left_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = source_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

pub fn flow_ovl_right_string() {
    let _a = p("fixture.rs:191:8 flow_ovl_right_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = source_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:206:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = source();
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:221:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = source_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

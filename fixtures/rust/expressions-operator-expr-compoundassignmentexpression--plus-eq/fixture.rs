use crate::rt::{d, p, t};
// The operator is += (the lexeme of the row's variant). On a type of the fixture it calls the method of
// std::ops::AddAssign that the fixture implements: an implicit call.
struct P {
    v: u8,
}

impl std::ops::AddAssign for P {
    fn add_assign(&mut self, o: P) {
        let _a = p("fixture.rs:9:8 add_assign");
        t(6);
        self.v += o.v;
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
    l += r;
    let mut a: u8 = 6;
    if d() {
        a = 255;
    }
    a +=
        right();
    t(100 + a as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait OvJ: Sized {
    fn plus_assign(&mut self, o: &Self);
    fn join(self, o: Self) -> Self;
}

impl OvJ for i64 {
    fn plus_assign(&mut self, o: &i64) {
        let _a = p("fixture.rs:50:8 plus_assign");
        *self += o;
    }

    fn join(self, o: i64) -> i64 {
        let _a = p("fixture.rs:55:8 join");
        self ^ o
    }
}

impl OvJ for String {
    fn plus_assign(&mut self, o: &String) {
        let _a = p("fixture.rs:62:8 plus_assign");
        self.push_str(o);
    }

    fn join(self, o: String) -> String {
        let _a = p("fixture.rs:67:8 join");
        self + &o
    }
}

struct OvA<T>(T);

impl<T: OvJ> std::ops::AddAssign for OvA<T> {
    fn add_assign(&mut self, o: OvA<T>) {
        let _a = p("fixture.rs:76:8 add_assign");
        self.0.plus_assign(&o.0);
    }
}

pub fn flow_left() {
    let _a = p("fixture.rs:82:8 flow_left");
    let mut x: i64 = source();
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_right() {
    let _a = p("fixture.rs:97:8 flow_right");
    let mut x: i64 = 10;
    let y: i64 = source();
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_ovl_left() {
    let _a = p("fixture.rs:112:8 flow_ovl_left");
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = source();
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_ovl_right() {
    let _a = p("fixture.rs:127:8 flow_ovl_right");
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = source();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn flow_left_string() {
    let _a = p("fixture.rs:142:8 flow_left_string");
    let mut x: String = source_string();
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_right_string() {
    let _a = p("fixture.rs:157:8 flow_right_string");
    let mut x: String = "c10".to_string();
    let y: String = source_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_ovl_left_string() {
    let _a = p("fixture.rs:172:8 flow_ovl_left_string");
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = source_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn flow_ovl_right_string() {
    let _a = p("fixture.rs:187:8 flow_ovl_right_string");
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = source_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:202:8 ctrl_1");
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = source();
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:217:8 ctrl_2");
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = source_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

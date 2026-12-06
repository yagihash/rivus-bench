use crate::rt::{d, p, t};

use std::cmp::Ordering;

// The operator is >= (the lexeme of the row's variant). On a type of the fixture it calls the PartialEq and
// PartialOrd that the fixture implements: `==` calls `eq`; `<` calls the provided `PartialOrd::lt` of std, which calls the
// `partial_cmp` of the fixture (the only method of PartialOrd that is written here), and so for `<=`, `>` and `>=`; `!=`
// calls the provided `ne`, which calls `eq`. The call that std makes into the fixture is an implicit call.
struct P {
    v: i32,
}

impl PartialEq for P {
    fn eq(&self, o: &P) -> bool {
        let _a = p("fixture.rs:14:8 eq");
        t(6);
        self.v == o.v
    }
}

impl PartialOrd for P {
    fn partial_cmp(&self, o: &P) -> Option<Ordering> {
        let _a = p("fixture.rs:22:8 partial_cmp");
        t(7);
        self.v.partial_cmp(&o.v)
    }
}

// On integers the operator is built in: no function of the fixture is called by it. The left operand is 1, 2 or 3 and the
// right one is 2: both outcomes of every comparison.
fn right() -> i32 {
    let _a = p("fixture.rs:31:4 right");
    t(5);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:37:8 fixture");
    t(1);
    let l = P { v: 1 };
    let r = P { v: 2 };
    let _c = l >= r;
    let mut a = 2;
    if d() {
        a = 1;
    } else if d() {
        a = 3;
    }
    if a >= right() {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

trait OvK: Sized {
    fn key(self) -> Self;
}

impl OvK for i64 {
    fn key(self) -> i64 {
        let _a = p("fixture.rs:66:8 key");
        self & 3
    }
}

impl OvK for String {
    fn key(self) -> String {
        let _a = p("fixture.rs:73:8 key");
        let n = self.len() - 2;
        self[n..].to_string()
    }
}

struct OvC<T>(T);

impl<T: PartialEq> PartialEq for OvC<T> {
    fn eq(&self, o: &OvC<T>) -> bool {
        let _a = p("fixture.rs:83:8 eq");
        self.0 == o.0
    }
}

impl<T: PartialOrd> PartialOrd for OvC<T> {
    fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
        let _a = p("fixture.rs:90:8 partial_cmp");
        self.0.partial_cmp(&o.0)
    }
}

pub fn flow_left() {
    let _a = p("fixture.rs:96:8 flow_left");
    let a0: i64 = source();
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a >= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_right() {
    let _a = p("fixture.rs:114:8 flow_right");
    let a0: i64 = 10;
    let b0: i64 = source();
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a >= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_ovl_left() {
    let _a = p("fixture.rs:132:8 flow_ovl_left");
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a >= b) as i64;
    let e0: i64 = source();
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_ovl_right() {
    let _a = p("fixture.rs:150:8 flow_ovl_right");
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a >= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = source();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_string() {
    let _a = p("fixture.rs:168:8 flow_left_string");
    let a0: String = source_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a >= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_right_string() {
    let _a = p("fixture.rs:186:8 flow_right_string");
    let a0: String = "c10".to_string();
    let b0: String = source_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a >= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_ovl_left_string() {
    let _a = p("fixture.rs:204:8 flow_ovl_left_string");
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a >= b) as i64;
    let e0: String = source_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn flow_ovl_right_string() {
    let _a = p("fixture.rs:222:8 flow_ovl_right_string");
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a >= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = source_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:240:8 ctrl_1");
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = source();
    let r = (a >= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:258:8 ctrl_2");
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = source_string();
    let r = (a >= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x >= y) as i64;
    sink(r * 2 + s);
}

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

// A reference does not own the value: it is not dropped where the reference ends, and a function that takes `&D` does not drop it;
// `&mut i32` writes through to the owner.
fn peek(x: &D) -> i32 {
    let _a = p("fixture.rs:16:4 peek");
    t(3);
    x.0
}

fn bump(n: &mut i32) {
    let _a = p("fixture.rs:22:4 bump");
    t(4);
    *n += 1;
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = D(11);
    let mut n = 0;
    if d() {
        n = peek(&a);
    }
    bump(&mut n);
    t(100 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlAcc { fn fl_acc(&mut self, o: &Self); }
impl FlAcc for i64 {
    fn fl_acc(&mut self, o: &i64) {
        let _a = p("fixture.rs:47:8 FlAcc::fl_acc");
        *self += *o;
    }
}
impl FlAcc for String {
    fn fl_acc(&mut self, o: &String) {
        let _a = p("fixture.rs:53:8 FlAcc::fl_acc");
        self.push_str(o);
    }
}

pub fn flow_read_shared() {
    let _a = p("fixture.rs:59:8 flow_read_shared");
    let a: i64 = source();
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn flow_write_mut() {
    let _a = p("fixture.rs:70:8 flow_write_mut");
    let a: i64 = 10;
    let mut m: i64 = source();
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn flow_read_shared_string() {
    let _a = p("fixture.rs:81:8 flow_read_shared_string");
    let a: String = source_string();
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn flow_write_mut_string() {
    let _a = p("fixture.rs:92:8 flow_write_mut_string");
    let a: String = "c10".to_string();
    let mut m: String = source_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:103:8 ctrl_1");
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = source();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:114:8 ctrl_2");
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = source_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

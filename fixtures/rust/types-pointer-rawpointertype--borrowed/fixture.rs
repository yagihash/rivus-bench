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

// A raw pointer does not own the value either, and the compiler does not check it: it is dereferenced in `unsafe` code, and it is
// not dropped where the pointer ends.
unsafe fn read(ptr: *const D) -> i32 {
    let _a = p("fixture.rs:16:11 read");
    t(3);
    unsafe { (*ptr).0 }
}

unsafe fn bump(ptr: *mut i32) {
    let _a = p("fixture.rs:22:11 bump");
    t(4);
    unsafe { *ptr += 1 };
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = D(11);
    let mut n = 0;
    let pa: *const D = &a;
    if d() {
        n = unsafe { read(pa) };
    }
    let pn: *mut i32 = &mut n;
    unsafe { bump(pn) };
    t(100 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait FlAcc { fn fl_acc(&mut self, o: &Self); }
impl FlAcc for i64 {
    fn fl_acc(&mut self, o: &i64) {
        let _a = p("fixture.rs:49:8 FlAcc::fl_acc");
        *self += *o;
    }
}
impl FlAcc for String {
    fn fl_acc(&mut self, o: &String) {
        let _a = p("fixture.rs:55:8 FlAcc::fl_acc");
        self.push_str(o);
    }
}

pub fn flow_read_shared() {
    let _a = p("fixture.rs:61:8 flow_read_shared");
    let a: i64 = source();
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn flow_write_mut() {
    let _a = p("fixture.rs:74:8 flow_write_mut");
    let a: i64 = 10;
    let mut m: i64 = source();
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn flow_read_shared_string() {
    let _a = p("fixture.rs:87:8 flow_read_shared_string");
    let a: String = source_string();
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn flow_write_mut_string() {
    let _a = p("fixture.rs:100:8 flow_write_mut_string");
    let a: String = "c10".to_string();
    let mut m: String = source_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:113:8 ctrl_1");
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = source();
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:126:8 ctrl_2");
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = source_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

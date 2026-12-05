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

use crate::rt::{sink, source};

pub fn flow_raw_read() {
    let _a = p("fixture.rs:47:8 flow_raw_read");
    let a: i64 = source();
    let u: i64 = 30;
    let mut n: i64 = 0;
    let pa: *const i64 = &a;
    let pn: *mut i64 = &mut n;
    unsafe { *pn = *pa + 20; }
    sink(n);
}

pub fn flow_raw_write() {
    let _a = p("fixture.rs:58:8 flow_raw_write");
    let a: i64 = 10;
    let u: i64 = 30;
    let mut n: i64 = 0;
    let pa: *const i64 = &a;
    let pn: *mut i64 = &mut n;
    unsafe { *pn = *pa + source(); }
    sink(n);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:69:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let mut n: i64 = 0;
    let pa: *const i64 = &a;
    let pn: *mut i64 = &mut n;
    unsafe { *pn = *pa + 20; }
    sink(n);
}

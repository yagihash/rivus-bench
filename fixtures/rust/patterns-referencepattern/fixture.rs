use crate::rt::{d, p, t};

// A type with a Drop of the fixture: the call of its drop shows when a value goes out of scope, and so whether a pattern moved it.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // `&0` matches through the reference; `&v` copies the value out of it.
    let r = &n;
    match r {
        &0 => {
            t(2);
        }
        &v => {
            t(3);
        }
    }
    let mut m = 0;
    if d() {
        m = 1;
    }
    let rm = &mut m;
    match rm {
        &mut 0 => {
            t(4);
        }
        &mut v => {
            t(5);
        }
    }
    // After `&` the default binding mode is by value again, so a `ref` is allowed and still only borrows the payload: it is
    // dropped with `s`, at the end of fixture.
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    match &s {
        &Some(ref x) => {
            t(6);
        }
        &None => {
            t(7);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_ref_copy() {
    let _a = p("fixture.rs:66:8 flow_ref_copy");
    let mut x: i64 = source();
    let r: &i64 = &x;
    let &y = r;
    x = 20;
    let _u: i64 = 30;
    sink(y + x);
}

pub fn flow_ref_owner() {
    let _a = p("fixture.rs:76:8 flow_ref_owner");
    let mut x: i64 = 10;
    let r: &i64 = &x;
    let &y = r;
    x = source();
    let _u: i64 = 30;
    sink(y + x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let mut x: i64 = 10;
    let r: &i64 = &x;
    let &y = r;
    x = 20;
    let _u: i64 = source();
    sink(y + x);
}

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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_ref_copy() {
    let _a = p("fixture.rs:66:8 flow_ref_copy");
    let a: i64 = source();
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn flow_ref_owner() {
    let _a = p("fixture.rs:79:8 flow_ref_owner");
    let a: i64 = 10;
    let b: i64 = source();
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn flow_ref_copy_string() {
    let _a = p("fixture.rs:92:8 flow_ref_copy_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn flow_ref_owner_string() {
    let _a = p("fixture.rs:105:8 flow_ref_owner_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:118:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = source();
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:131:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = source_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

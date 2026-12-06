use crate::rt::{d, p, t};

// A type with a Drop of the fixture: where its drop runs shows whether a binding moved the value out of its owner. A binding
// by value moves it, so it is dropped at the end of the arm that owns the binding; `ref`, `ref mut` and the default binding
// mode through a reference only borrow it, so it is dropped with its owner, at the end of fixture.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:11:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    // The scrutinee is a reference, so the pattern `Some(x)` binds by reference (match ergonomics): `x` is a `&Noisy`.
    match &s {
        Some(x) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(4);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_dbm_ref() {
    let _a = p("fixture.rs:41:8 flow_dbm_ref");
    let a: i64 = source();
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn flow_dbm_mut() {
    let _a = p("fixture.rs:70:8 flow_dbm_mut");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = source();
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn flow_dbm_ref_string() {
    let _a = p("fixture.rs:99:8 flow_dbm_ref_string");
    let a: String = source_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn flow_dbm_mut_string() {
    let _a = p("fixture.rs:128:8 flow_dbm_mut_string");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = source_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:157:8 ctrl_1");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = source();
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:186:8 ctrl_2");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = source_string();
    let z: String = r + &x;
    sink_string(z);
}

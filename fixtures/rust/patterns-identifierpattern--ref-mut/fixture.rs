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
    let mut k = 0;
    if d() {
        k = 1;
    }
    let mut s = None;
    if d() {
        s = Some(Noisy { n: k });
    }
    // `ref mut` borrows the payload mutably: the arm changes it in place, and a later branch reads the change.
    match s {
        Some(ref mut c) => {
            c.n += 1;
            t(2);
        }
        None => {
            t(3);
        }
    }
    if let Some(c) = &s {
        if c.n > 1 {
            t(4);
        } else {
            t(5);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_mut_write() {
    let _a = p("fixture.rs:52:8 flow_mut_write");
    let mut o: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = source();
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn flow_mut_none() {
    let _a = p("fixture.rs:72:8 flow_mut_none");
    let mut o: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => source(),
    };
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:92:8 ctrl_1");
    let mut o: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

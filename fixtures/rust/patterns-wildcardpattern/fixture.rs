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
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    // `_` binds nothing, so it does not move the payload: it stays in `s` until the end of fixture.
    match s {
        Some(_) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(4);
    // `let _ =` binds nothing either: the temporary is dropped at the end of its statement, while `let _x =` keeps the value
    // until the end of the scope.
    let _ = Noisy { n: 2 };
    t(5);
    let _x = Noisy { n: 3 };
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
impl Acc for i64 {
    fn acc(&self, v: &i64) -> i64 {
        let _a = p("fixture.rs:46:8 acc");
        self * 100000 + v
    }
}
impl Acc for String {
    fn acc(&self, v: &String) -> String {
        let _a = p("fixture.rs:52:8 acc");
        format!("{}{}", self, v)
    }
}
struct Gd<'a, T: Acc> {
    v: T,
    log: &'a std::cell::Cell<T>,
}

impl<T: Acc> Drop for Gd<'_, T> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:63:8 drop");
        let o = self.log.take();
        let n = o.acc(&self.v);
        self.log.set(n);
    }
}

pub fn flow_let_wildcard() {
    let _a = p("fixture.rs:71:8 flow_let_wildcard");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b: i64 = 20;
    let s = Some(Gd { v: b, log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: source(), log: &log };
    let r = log.take();
    sink(r);
    let _ = &s;
}

pub fn flow_let_wildcard_string() {
    let _a = p("fixture.rs:87:8 flow_let_wildcard_string");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b: String = "c20".to_string();
    let s = Some(Gd { v: b, log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: source_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &s;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:103:8 ctrl_1");
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b: i64 = source();
    let s = Some(Gd { v: b, log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: 10, log: &log };
    let r = log.take();
    sink(r);
    let _ = &s;
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:119:8 ctrl_2");
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b: String = source_string();
    let s = Some(Gd { v: b, log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: "c10".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &s;
}

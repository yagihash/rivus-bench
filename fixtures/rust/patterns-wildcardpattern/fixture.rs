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

use crate::rt::{sink, source};

struct Gd<'a> {
    v: i64,
    log: &'a std::cell::Cell<i64>,
}

impl Drop for Gd<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:50:8 drop");
        let o = self.log.get();
        self.log.set(o * 100000 + self.v);
    }
}

pub fn flow_let_wildcard() {
    let _a = p("fixture.rs:57:8 flow_let_wildcard");
    let log = std::cell::Cell::new(0);
    let s = Some(Gd { v: 20, log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: source(), log: &log };
    sink(log.get());
    let _ = &s;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:70:8 ctrl_1");
    let log = std::cell::Cell::new(0);
    let s = Some(Gd { v: source(), log: &log });
    match s {
        Some(_) => {}
        None => {}
    }
    let _ = Gd { v: 10, log: &log };
    sink(log.get());
    let _ = &s;
}

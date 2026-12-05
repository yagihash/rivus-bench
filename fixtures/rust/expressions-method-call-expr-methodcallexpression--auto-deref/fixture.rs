use crate::rt::{p, t};
use std::ops::Deref;

struct S {
    v: i32,
}

impl S {
    fn get(&self) -> i32 {
        let _a = p("fixture.rs:9:8 get");
        t(5);
        self.v
    }

    fn bump(&mut self) {
        let _a = p("fixture.rs:15:8 bump");
        t(6);
        self.v += 1;
    }
}

// W derefs to S: `w.get()` calls deref (an implicit call), then get on the S it returns.
struct W {
    s: S,
}

impl Deref for W {
    type Target = S;
    fn deref(&self) -> &S {
        let _a = p("fixture.rs:29:8 deref");
        t(7);
        &self.s
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let w = W { s: S { v: 1 } };
    let v = w.get();
    t(100 + v);
    t(9);
}

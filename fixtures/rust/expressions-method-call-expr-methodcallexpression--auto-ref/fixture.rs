use crate::rt::{p, t};

struct S {
    v: i32,
}

impl S {
    fn get(&self) -> i32 {
        let _a = p("fixture.rs:8:8 get");
        t(5);
        self.v
    }

    fn bump(&mut self) {
        let _a = p("fixture.rs:14:8 bump");
        t(6);
        self.v += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    // The receiver is borrowed by the call, as `&mut S` for bump and `&S` for get, with no `&` written.
    let mut s = S { v: 1 };
    s.bump();
    let v = s.get();
    t(100 + v);
    t(9);
}

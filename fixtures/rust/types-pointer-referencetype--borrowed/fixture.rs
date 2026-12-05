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

// A reference does not own the value: it is not dropped where the reference ends, and a function that takes `&D` does not drop it;
// `&mut i32` writes through to the owner.
fn peek(x: &D) -> i32 {
    let _a = p("fixture.rs:16:4 peek");
    t(3);
    x.0
}

fn bump(n: &mut i32) {
    let _a = p("fixture.rs:22:4 bump");
    t(4);
    *n += 1;
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = D(11);
    let mut n = 0;
    if d() {
        n = peek(&a);
    }
    bump(&mut n);
    t(100 + n);
    t(9);
}

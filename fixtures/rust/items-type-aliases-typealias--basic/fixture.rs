use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

// An alias is another name for the type, nothing more: a value made through it is the same type, with the same `Drop`, and a
// struct expression and a function pointer type can use it.
type Held = D;
type Maker = fn(i32) -> Held;

fn make(id: i32) -> Held {
    let _a = p("fixture.rs:20:4 make");
    t(2);
    Held { id }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let f: Maker = make;
    let _a = f(11);
    if d() {
        let _b: Held = Held { id: 12 };
        t(3);
    }
    t(9);
}

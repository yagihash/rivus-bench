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

struct Wrapper(Noisy);

enum Shape {
    Circle(u8),
    Square(u8, u8),
    Empty,
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let mut s = Shape::Empty;
    if d() {
        s = Shape::Circle(1);
    }
    if d() {
        s = Shape::Square(2, 3);
    }
    // The variant decides the arm; the fields are bound in order.
    match s {
        Shape::Circle(r) => {
            t(2);
        }
        Shape::Square(w, h) => {
            t(3);
        }
        Shape::Empty => {
            t(4);
        }
    }
    // A tuple struct pattern on a struct cannot fail: `inner` moves out of the wrapper.
    let w = Wrapper(Noisy { n: 1 });
    let Wrapper(inner) = w;
    t(5);
    t(9);
}

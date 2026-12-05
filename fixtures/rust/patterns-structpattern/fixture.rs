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

struct Point {
    x: i32,
    y: i32,
}

struct Owner {
    id: u8,
    tag: Noisy,
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let mut x = 0;
    let mut y = 0;
    if d() {
        x = 1;
    }
    if d() {
        y = 1;
    }
    let p = Point { x, y };
    // Fields are matched by name, a literal makes the arm refutable, `..` leaves the other fields out.
    match p {
        Point { x: 0, y: 0 } => {
            t(2);
        }
        Point { x: 0, .. } => {
            t(3);
        }
        Point { x: px, y } => {
            t(4);
        }
    }
    // The shorthand `tag` binds the field of that name by value: it moves out of `o`, and `id` stays.
    let o = Owner {
        id: 1,
        tag: Noisy { n: 1 },
    };
    let Owner { tag, .. } = o;
    t(5);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct S {
    a: i64,
    b: i64,
}

pub fn flow_field_shorthand() {
    let _a = p("fixture.rs:68:8 flow_field_shorthand");
    let s = S { a: source(), b: 20 };
    let _u: i64 = 30;
    let S { a, b: r } = s;
    sink(a + r);
}

pub fn flow_field_rename() {
    let _a = p("fixture.rs:76:8 flow_field_rename");
    let s = S { a: 10, b: source() };
    let _u: i64 = 30;
    let S { a, b: r } = s;
    sink(a + r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:84:8 ctrl_1");
    let s = S { a: 10, b: 20 };
    let _u: i64 = source();
    let S { a, b: r } = s;
    sink(a + r);
}

use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`, as in `IfExpression#if-let-temporary`. The mark in `drop` is the one the value is made with,
// so the marks of the run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

impl D {
    fn get(&self, ok: bool) -> Option<i32> {
        let _a = p("fixture.rs:17:8 get");
        if ok { Some(self.id) } else { None }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    // Edition 2024 changed the `if let` scrutinee and the tail expression of a block, not this one: the temporary of the scrutinee of a
    // `match` lives to the end of the whole `match`, so it is dropped after the arm has run (`IfExpression#if-let-temporary`: before the `else` branch).
    match (D { id: 11 }).get(d()) {
        Some(_v) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(9);
}

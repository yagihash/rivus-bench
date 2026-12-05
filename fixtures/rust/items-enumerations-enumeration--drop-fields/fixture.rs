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

// Only the fields of the variant that the value has are dropped: a tuple variant in the order of its positions, a struct variant in
// the order of its declaration (not of the expression that made the value), and a unit variant has none.
enum E {
    Tuple(D, D),
    Fields { first: D, second: D },
    Unit,
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let first = D(11);
    let second = D(12);
    let _a = E::Tuple(first, second);
    let mut b = E::Unit;
    if d() {
        let first = D(21);
        let second = D(22);
        b = E::Fields { second, first };
    }
    t(2);
    drop(b);
    t(9);
}

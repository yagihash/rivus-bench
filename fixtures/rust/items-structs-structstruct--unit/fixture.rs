use crate::rt::{d, p, t};

// A unit struct has no fields and `;` in place of the braces; the value is the name. It has its own `Drop`, called at the end of the scope.
struct U;

impl Drop for U {
    fn drop(&mut self) {
        let _a = p("fixture.rs:7:8 drop");
        t(5);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:13:8 fixture");
    t(1);
    let _u = U;
    t(2);
    if d() {
        t(3);
    }
    t(9);
}

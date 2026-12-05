use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    if d() {
        // An item declared in a block is a statement of it; it is visible in the whole block.
        fn inner(v: i32) -> i32 {
            let _a = p("fixture.rs:8:12 inner");
            v + 1
        }
        t(inner(1));
    }
    t(9);
}

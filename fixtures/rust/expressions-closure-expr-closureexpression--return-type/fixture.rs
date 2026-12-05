use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // A return type makes the body a block: `|x: i32| -> i32 { .. }`.
    let inc = |x: i32| -> i32 {
        let _a = p("fixture.rs:7:15 closure");
        t(2);
        if d() {
            t(3);
        }
        x + 1
    };
    let a = inc(1);
    t(100 + a);
    t(9);
}

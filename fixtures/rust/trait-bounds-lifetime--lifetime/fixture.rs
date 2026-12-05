use crate::rt::{d, p, t};

fn pick(x: &'static i32, y: &'_ i32) -> i32 {
    let _a = p("fixture.rs:3:4 pick");
    t(7);
    *x + *y
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    let v = pick(&1, &2);
    t(100 + v);
    t(9);
}

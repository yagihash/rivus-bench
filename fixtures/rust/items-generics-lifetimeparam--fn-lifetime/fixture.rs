use crate::rt::{d, p, t};

fn first<'a>(x: &'a i32, _y: &i32) -> &'a i32 {
    let _a = p("fixture.rs:3:4 first");
    t(7);
    x
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    let a = 1;
    let b = 2;
    let r = first(&a, &b);
    t(100 + *r);
    t(9);
}

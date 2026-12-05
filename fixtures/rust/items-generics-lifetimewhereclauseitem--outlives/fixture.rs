use crate::rt::{d, p, t};

// `'b: 'a` lets the function return either reference as a `&'a i32`.
fn longer<'a, 'b>(x: &'a i32, y: &'b i32) -> &'a i32 where 'b: 'a {
    let _a = p("fixture.rs:4:4 longer");
    t(7);
    if d() {
        x
    } else {
        y
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:14:8 fixture");
    t(1);
    let a = 1;
    let b = 2;
    let r = longer(&a, &b);
    t(100 + *r);
    t(9);
}

use crate::rt::{d, p, t};

// `'b: 'a` in the parameter list: the function may return either reference as a `&'a i32`.
fn longer<'a, 'b: 'a>(x: &'a i32, y: &'b i32) -> &'a i32 {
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

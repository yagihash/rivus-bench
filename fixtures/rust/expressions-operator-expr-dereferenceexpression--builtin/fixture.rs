use crate::rt::{d, p, t};

// `*` on a reference or a Box of std is built in and calls nothing of the fixture.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 7;
    }
    let r = &x;
    let b = Box::new(x);
    t(100 + *r);
    t(200 + *b);
    t(9);
}

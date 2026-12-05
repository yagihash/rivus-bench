use crate::rt::{d, p, t};
pub fn fixture() {
    let _a = p("fixture.rs:2:8 fixture");
    t(1);
    // Indexing an array is built in: nothing of the fixture is called.
    let a = [10, 20, 30];
    let mut i = 0;
    if d() {
        i = 1;
    }
    t(100 + a[i]);
    t(9);
}

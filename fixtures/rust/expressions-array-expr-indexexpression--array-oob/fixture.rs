use crate::rt::{d, p, t};
pub fn fixture() {
    let _a = p("fixture.rs:2:8 fixture");
    t(1);
    // An index that is out of bounds panics, which ends the run: the index comes from a decision, so the compiler does not see it.
    let a = [10, 20, 30];
    let mut i = 1;
    if d() {
        i = 5;
    }
    t(100 + a[i]);
    t(9);
}

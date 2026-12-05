use crate::rt::{d, p, t};
// The value is 0, 2, 3 or 5: below the range, inside it, on the bound 3, and above it. Whether the bound 3 is in the range
// is what tells the forms apart: the arm `1..=3` is taken for some of the four values and fails for the others.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 2;
    }
    if d() {
        n = 3;
    }
    if d() {
        n = 5;
    }
    match n {
        1..=3 => {
            t(2);
        }
        _ => {
            t(3);
        }
    }
    t(9);
}

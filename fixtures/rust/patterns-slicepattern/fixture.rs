use crate::rt::{d, p, t};

// A type with a Drop of the fixture: the call of its drop shows when a value goes out of scope, and so whether a pattern moved it.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut v = Vec::new();
    if d() {
        v.push(1);
    }
    if d() {
        v.push(2);
    }
    // The length of the slice decides the arm.
    match v.as_slice() {
        [] => {
            t(2);
        }
        [x] => {
            t(3);
        }
        [first, .., last] => {
            t(4);
        }
    }
    // An array pattern of its own length cannot fail, and moves the elements out of the array.
    let arr = [Noisy { n: 1 }, Noisy { n: 2 }];
    let [a, b] = arr;
    t(5);
    t(9);
}

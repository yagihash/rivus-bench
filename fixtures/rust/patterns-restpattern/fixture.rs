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
    // `..` stands for the fields that the pattern does not name: only `first` moves out of the tuple.
    let three = (Noisy { n: 1 }, Noisy { n: 2 }, 3);
    let (first, ..) = three;
    t(2);
    let arr = [Noisy { n: 4 }, Noisy { n: 5 }, Noisy { n: 6 }];
    let [head, ..] = arr;
    t(3);
    // `..` in a refutable pattern: the first element decides the arm.
    let mut a = 0;
    if d() {
        a = 1;
    }
    match (a, 7, 8) {
        (0, ..) => {
            t(4);
        }
        (_, ..) => {
            t(5);
        }
    }
    t(9);
}

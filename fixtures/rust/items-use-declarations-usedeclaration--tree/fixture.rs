use crate::rt::{d, p, t};

mod m {
    use crate::rt::{p, t};

    pub fn one(x: i32) -> i32 {
        let _a = p("fixture.rs:6:12 m::one");
        t(2);
        x + 1
    }

    pub fn two(x: i32) -> i32 {
        let _a = p("fixture.rs:12:12 m::two");
        t(3);
        x + 2
    }

    pub mod inner {
        use crate::rt::{p, t};

        pub fn three(x: i32) -> i32 {
            let _a = p("fixture.rs:21:16 m::inner::three");
            t(4);
            x + 3
        }
    }
}

// A tree: one path with several names, a nested tree, and `self` for the module itself.
use m::{inner::{self, three}, one, two};

pub fn fixture() {
    let _a = p("fixture.rs:32:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let a = one(x);
    let y = a + two(x);
    let b = three(y);
    let z = b + inner::three(y);
    t(200 + z);
    t(100 + y);
    t(9);
}

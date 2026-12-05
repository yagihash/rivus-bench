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

// `*` brings in every public name of the module.
use m::*;

pub fn fixture() {
    let _a = p("fixture.rs:32:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let a = one(x);
    let y = a + two(x);
    t(100 + y);
    t(9);
}

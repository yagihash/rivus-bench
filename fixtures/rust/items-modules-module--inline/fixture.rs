use crate::rt::{d, p, t};

// A module is a namespace: the calls are the same as without it, and the position of the callee is the one in the module.
mod outer {
    use crate::rt::{p, t};

    pub fn one(x: i32) -> i32 {
        let _a = p("fixture.rs:7:12 outer::one");
        t(2);
        x + 1
    }

    pub mod inner {
        use crate::rt::{p, t};

        pub fn two(x: i32) -> i32 {
            let _a = p("fixture.rs:16:16 outer::inner::two");
            t(3);
            super::one(x) + 1
        }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = outer::inner::two(x);
    t(100 + y);
    t(9);
}

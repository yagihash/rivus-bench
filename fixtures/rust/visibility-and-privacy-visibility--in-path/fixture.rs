use crate::rt::{d, p, t};

// The visibility of an item decides which module may name it, and nothing else: the calls and the marks are those of the same program with the item
// public. `pub(in crate::fixture::outer)` is the form of the variant, and the function is called from the module that the form allows.
mod outer {
    use crate::rt::{p, t};

    pub mod inner {
        use crate::rt::{p, t};

        pub(in crate::fixture::outer)
        fn shown(x: i32) -> i32 {
            let _a = p("fixture.rs:12:12 outer::inner::shown");
            t(2);
            x + 1
        }

        pub fn within(x: i32) -> i32 {
            let _a = p("fixture.rs:18:16 outer::inner::within");
            t(3);
            shown(x)
        }
    }

    pub fn call(x: i32) -> i32 {
        let _a = p("fixture.rs:25:12 outer::call");
        t(4);
        inner::shown(x)
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:32:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = outer::call(x);
    t(100 + y);
    t(9);
}

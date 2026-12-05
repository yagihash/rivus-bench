use crate::rt::{d, p, t};

// The visibility of an item decides which module may name it, and nothing else: the calls and the marks are those of the same program with the item
// public. `pub(self)` is the form of the variant, and the function is called from the module that the form allows. `pub(self)` is private to
// its own module, so it is called from inside `inner` only.
mod outer {
    use crate::rt::{p, t};

    pub mod inner {
        use crate::rt::{p, t};

        pub(self)
        fn shown(x: i32) -> i32 {
            let _a = p("fixture.rs:13:12 outer::inner::shown");
            t(2);
            x + 1
        }

        pub fn within(x: i32) -> i32 {
            let _a = p("fixture.rs:19:16 outer::inner::within");
            t(3);
            shown(x)
        }
    }

    pub fn call(x: i32) -> i32 {
        let _a = p("fixture.rs:26:12 outer::call");
        t(4);
        inner::within(x)
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:33:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = outer::call(x);
    t(100 + y);
    t(9);
}

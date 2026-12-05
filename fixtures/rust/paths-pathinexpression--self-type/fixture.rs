use crate::rt::{p, t};
struct Dog {
    n: i32,
}

impl Dog {
    fn make(n: i32) -> Self {
        let _a = p("fixture.rs:7:8 make");
        t(5);
        Self { n }
    }

    // `Self` is the type of the impl, in the return type and in the path `Self::make`.
    fn twice() -> Self {
        let _a = p("fixture.rs:14:8 twice");
        t(6);
        Self::make(2)
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let dog = Dog::twice();
    t(100 + dog.n);
    t(9);
}

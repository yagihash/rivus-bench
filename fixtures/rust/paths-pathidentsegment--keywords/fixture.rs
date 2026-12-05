use crate::rt::{p, t};

fn base() -> i32 {
    let _a = p("fixture.rs:3:4 base");
    t(5);
    1
}

mod inner {
    use crate::rt::{p, t};

    pub fn call() -> i32 {
        let _a = p("fixture.rs:12:12 call");
        t(6);
        super::base()
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    let v = self::inner::call();
    t(100 + v);
    t(9);
}

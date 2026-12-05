use crate::rt::{p, t};

mod shapes {
    use crate::rt::{p, t};

    pub struct Dog;

    impl Dog {
        pub fn name(&self) -> i32 {
            let _a = p("fixture.rs:9:16 name");
            t(5);
            1
        }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let d: self::shapes::Dog = self::shapes::Dog;
    let v = d.name();
    t(100 + v);
    t(9);
}

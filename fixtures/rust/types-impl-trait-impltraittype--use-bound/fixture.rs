use crate::rt::{p, t};

trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(5);
        1
    }
}

struct Ref<'a> {
    dog: &'a Dog,
}

impl Named for Ref<'_> {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:22:8 name");
        t(6);
        self.dog.name()
    }
}

// `use<'a>` lists what the returned type captures: the lifetime `'a`, which it holds in `dog`.
fn wrap<'a>(dog: &'a Dog) -> impl Named + use<'a> {
    let _a = p("fixture.rs:30:4 wrap");
    t(7);
    Ref { dog }
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let dog = Dog;
    let w = wrap(&dog);
    let v = w.name();
    t(100 + v);
    t(9);
}

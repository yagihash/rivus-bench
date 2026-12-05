use crate::rt::{d, p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:9:8 name");
        t(5);
        1
    }
}

// `?Sized` lifts the implicit `Sized` bound, so `T` may be `dyn Named`: the call goes through a vtable.
fn pick<T: ?Sized + Named>(x: &T) -> i32 {
    let _a = p("fixture.rs:17:4 pick");
    t(7);
    x.name()
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let b: Box<dyn Named> = Box::new(Dog);
    let v = pick(&*b);
    t(100 + v);
    t(9);
}

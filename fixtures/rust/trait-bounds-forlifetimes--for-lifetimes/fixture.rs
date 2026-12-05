use crate::rt::{d, p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

// Implemented for the reference, not for Dog: `&'a Dog: Named` for every `'a`.
impl<'a> Named for &'a Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:10:8 name");
        t(5);
        1
    }
}

// A higher-ranked bound: `for<'a>` says the bound holds for a reference of any lifetime, as the local borrow here has.
fn pick<T>(x: T) -> i32 where for<'a> &'a T: Named {
    let _a = p("fixture.rs:18:4 pick");
    t(7);
    (&x).name()
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let v = pick(Dog);
    t(100 + v);
    t(9);
}

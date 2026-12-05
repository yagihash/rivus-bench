use crate::rt::{d, p, t};
trait Named {
    fn name(&self) -> i32;
}

struct Dog;

trait Loud {
    fn volume(&self) -> i32;
}

impl Named for Dog {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:13:8 name");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn volume(&self) -> i32 {
        let _a = p("fixture.rs:21:8 volume");
        t(6);
        2
    }
}

// A type parameter with two trait bounds: both traits' methods can be called on it.
fn both<T: Named + Loud>(x: &T) -> i32 {
    let _a = p("fixture.rs:29:4 both");
    t(7);
    let n = x.name();
    n + x.volume()
}

pub fn fixture() {
    let _a = p("fixture.rs:36:8 fixture");
    t(1);
    let v = both(&Dog);
    t(100 + v);
    t(9);
}

use crate::rt::{p, t};
trait Named {
    fn id(&self) -> i32;
}

trait Loud {
    fn id(&self) -> i32;
}

struct Dog;

impl Named for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:13:8 id");
        t(5);
        1
    }
}

impl Loud for Dog {
    fn id(&self) -> i32 {
        let _a = p("fixture.rs:21:8 id");
        t(6);
        2
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = <Dog as Named>::id(&Dog);
    let b = <Dog as Loud>::id(&Dog);
    t(100 + a + b);
    t(9);
}

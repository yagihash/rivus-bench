use crate::rt::{p, t};

trait Speak {
    fn name(&self) -> i32;

    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:6:8 speak");
        t(5);
        self.name()
    }
}

struct Quiet;

impl Speak for Quiet {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:16:8 name");
        t(6);
        1
    }
}

struct Loud;

// The impl writes its own `speak`: calls on a Loud reach it, and the trait's default body is not run.
impl Speak for Loud {
    fn name(&self) -> i32 {
        let _a = p("fixture.rs:27:8 name");
        t(7);
        2
    }

    fn speak(&self) -> i32 {
        let _a = p("fixture.rs:33:8 speak");
        t(8);
        self.name() + 10
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:40:8 fixture");
    t(1);
    let a = Quiet.speak();
    let b = Loud.speak();
    t(100 + a + b);
    t(9);
}

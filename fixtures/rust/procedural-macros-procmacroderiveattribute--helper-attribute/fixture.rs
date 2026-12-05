use crate::rt::{d, p, t};
use pm::Tagged;

// A procedural macro is a function in a crate of its own (`pm/`, in this fixture directory: a path dependency that uses only `proc_macro` of the
// toolchain), run by the compiler on the tokens of the item. The code it returns is compiled where the derive is. Its tokens are made from
// text, so they have the span of the call site: the derive in the attribute, and that is where the backtrace puts the call that the generated
// code makes (`step(2)` is written by no line of this file).
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:8:4 step");
    t(n);
    n
}

// `attributes(tag)` makes `#[tag(...)]` an attribute that the compiler accepts and ignores (a helper attribute): the macro is the one that reads it,
// and here it puts the number in the call that it generates.
#[derive(Tagged)]
#[tag(3)]
struct S;

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let a = S.run();
    if d() {
        t(a + S.run());
    }
    t(9);
}


use crate::rt::{d, p, t};

// `#[must_use]` (with or without a message, on a function or a type) makes the compiler warn when a value is thrown away. It changes nothing
// that runs: the calls and the order are those of the same code without it. The values here are all used, as a fixture builds without warnings.
#[must_use]
fn make(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 make");
    t(n);
    n
}

#[must_use = "the number is the answer"]
fn answer(n: i32) -> i32 {
    let _a = p("fixture.rs:13:4 answer");
    t(n);
    n + 1
}

#[must_use]
struct Token(i32);

fn token(n: i32) -> Token {
    let _a = p("fixture.rs:22:4 token");
    t(n);
    Token(n)
}

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    let a = make(2);
    let b = answer(a + 1);
    let k = token(b + 1);
    if d() {
        t(k.0 + 1);
    }
    t(9);
}

use crate::rt::{d, p, t};

// The macros of these fixtures say `#[collapse_debuginfo(yes)]`: the debug info of what they expand to is the invocation, so the call that the
// transcriber writes is found by the backtrace at the invocation site (`name!(`), where no call is written: the kind `macro-expansion`.
// Without the attribute the site is the call's own tokens in the transcriber (`CollapseDebuginfoAttribute#no`). Calls in the arguments of an
// invocation keep their own position, and are explicit calls.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:7:4 step");
    t(n);
    n
}

// A `macro_rules!` name is in scope from its definition to the end of the block that holds it (textual scope), and a later definition of the same name
// hides the earlier one from there on: the same invocation `which!()` expands to a different call each time, and to the earlier one again when the
// block with the newer definition is over.
#[collapse_debuginfo(yes)]
macro_rules! which {
    () => {
        step(2)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let a = which!();
    #[collapse_debuginfo(yes)]
    macro_rules! which {
        () => {
            step(3)
        };
    }
    let b = which!();
    {
        #[collapse_debuginfo(yes)]
        macro_rules! which {
            () => {
                step(4)
            };
        }
        let c = which!();
        t(c);
    }
    let e = which!();
    if d() {
        t(a + b + e);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_later_definition() {
    let _a = p("fixture.rs:55:8 flow_later_definition");
    let x: i64 = source();
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn flow_later_definition_string() {
    let _a = p("fixture.rs:70:8 flow_later_definition_string");
    let x: String = source_string();
    let y: String = "c20".to_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:85:8 ctrl_1");
    let x: i64 = 10;
    let y: i64 = source();
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:100:8 ctrl_2");
    let x: String = "c10".to_string();
    let y: String = source_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

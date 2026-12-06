use crate::rt::{d, p, t};

// A macro is expanded where it is written, as what the position takes: an expression, statements, items or a pattern. The macros of the other variants say
// `#[collapse_debuginfo(yes)]` (see `MacroRulesDefinition`), so the call that a transcriber writes is found at the invocation. A marker `t(n)` is
// never written in a transcriber: `Location::caller()` in expanded code is the outermost invocation, so the mark would be taken for one of the caller.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:6:4 step");
    t(n);
    n
}

// In item position the expansion is items. The function that it declares is called by its name (an item's name in a transcriber is not hygienic, and
// a name that the macro writes is the one the caller sees). The call that its body makes is found at its own tokens in the transcriber, also with
// `collapse_debuginfo(yes)` (checked on the toolchain: the collapse is for statements and expressions expanded in a body, and the body of a function
// that a macro declares keeps its own positions), so it is an explicit call and `declare!` has no `macro-expansion` call.
#[collapse_debuginfo(yes)]
macro_rules! declare {
    ($n:expr) => {
        fn alpha() -> i32 {
            let _a = p("fixture.rs:19:12 alpha");
            step($n)
        }
    };
}

declare!(2);

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    alpha();
    if d() {
        alpha();
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_item_call() {
    let _a = p("fixture.rs:42:8 flow_item_call");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:46:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = source();
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    sink(r);
}

pub fn flow_item_call_string() {
    let _a = p("fixture.rs:59:8 flow_item_call_string");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("fixture.rs:63:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:76:8 ctrl_1");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:80:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = source();
    declare!(y);
    let r = alpha(x);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:93:8 ctrl_2");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("fixture.rs:97:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}

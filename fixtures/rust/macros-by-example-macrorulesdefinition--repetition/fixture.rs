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

// `$( ... ) sep op` repeats a part of the transcriber once for each match: `*` is zero or more, `+` one or more, `?` zero or one, and the
// separator is between the matches. The calls come out in the order of the arguments.
#[collapse_debuginfo(yes)]
macro_rules! steps {
    ($($n:expr),*) => {
        $( step($n); )*
    };
}

#[collapse_debuginfo(yes)]
macro_rules! sum {
    ($first:expr $(, $rest:expr)+) => {
        step($first)
        $(
            + step($rest)
        )+
    };
}

#[collapse_debuginfo(yes)]
macro_rules! maybe {
    ($a:expr $(, $b:expr)?) => {
        step($a)
        $(
            + step($b)
        )?
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:42:8 fixture");
    t(1);
    steps!(2, 3, 4);
    steps!();
    let s = sum!(5, 6, 7);
    let m = maybe!(8);
    if d() {
        t(s + m + maybe!(12, 13));
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_repeat_first() {
    let _a = p("fixture.rs:59:8 flow_repeat_first");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn flow_repeat_second() {
    let _a = p("fixture.rs:71:8 flow_repeat_second");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = source();
    let r = tail!(x, y, z);
    sink(r);
}

pub fn flow_repeat_first_string() {
    let _a = p("fixture.rs:83:8 flow_repeat_first_string");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}

pub fn flow_repeat_second_string() {
    let _a = p("fixture.rs:95:8 flow_repeat_second_string");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let z: String = source_string();
    let r = tail!(x, y, z);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:107:8 ctrl_1");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:119:8 ctrl_2");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}

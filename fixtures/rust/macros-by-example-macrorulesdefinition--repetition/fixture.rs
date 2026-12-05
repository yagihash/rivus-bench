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

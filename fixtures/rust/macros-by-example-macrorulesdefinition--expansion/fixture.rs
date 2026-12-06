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

// `$e:expr` is not evaluated once and bound: the tokens of the expression are pasted at each use, so `step(2)` here is called twice.
macro_rules! twice {
    ($e:expr) => { {
        let a = $e;
        let b = $e;
        a + b
    } };
}

#[collapse_debuginfo(yes)]
macro_rules! call_step {
    ($n:expr) => {
        step($n)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:29:8 fixture");
    t(1);
    let x = twice!(step(2));
    let y = call_step!(3);
    if d() {
        call_step!(x + y);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_expansion_arg() {
    let _a = p("fixture.rs:44:8 flow_expansion_arg");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn flow_expansion_arg_string() {
    let _a = p("fixture.rs:63:8 flow_expansion_arg_string");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = source_string();
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:82:8 ctrl_1");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:101:8 ctrl_2");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = source_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

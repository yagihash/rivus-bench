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

// A name that the transcriber declares is not the name of the caller, even when they are spelled alike: `x` in `shadow!` is not the `x` of
// `fixture`, so `step(x)` in the argument sees the caller's `x` (the mark is 5, not 100). A name that comes in as `$i:ident` is the caller's,
// and `make!(y, 6)` declares a `y` that `fixture` can use.
#[collapse_debuginfo(yes)]
macro_rules! shadow {
    ($e:expr) => { {
        let x = 100;
        $e + x
    } };
}

#[collapse_debuginfo(yes)]
macro_rules! make {
    ($i:ident, $v:expr) => {
        let $i = step($v);
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    let x = 5;
    let r = shadow!(step(x));
    make!(y, 6);
    if d() {
        t(r + y);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_hygiene_arg() {
    let _a = p("fixture.rs:47:8 flow_hygiene_arg");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = source();
    let u: i64 = 30;
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn flow_hygiene_ident() {
    let _a = p("fixture.rs:62:8 flow_hygiene_ident");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = 10;
    let u: i64 = 30;
    let r = shadow!(x, u);
    make!(y, source());
    sink(r + &y);
}

pub fn flow_hygiene_arg_string() {
    let _a = p("fixture.rs:77:8 flow_hygiene_arg_string");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = source_string();
    let u: String = "c30".to_string();
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}

pub fn flow_hygiene_ident_string() {
    let _a = p("fixture.rs:92:8 flow_hygiene_ident_string");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = "c10".to_string();
    let u: String = "c30".to_string();
    let r = shadow!(x, u);
    make!(y, source_string());
    sink_string(r + &y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:107:8 ctrl_1");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = 10;
    let u: i64 = source();
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:122:8 ctrl_2");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = "c10".to_string();
    let u: String = source_string();
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}

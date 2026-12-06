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

// The specifier after `$name:` says what the argument is parsed as, and so what it can be pasted as. `block`, `stmt`, `path`, `ty` and `pat`
// here; `Counter::default` is a call that the transcriber writes by way of the type (`<$t>::default()`).
struct Counter {
    n: i32,
}

impl Default for Counter {
    fn default() -> Counter {
        let _a = p("fixture.rs:20:8 default");
        t(2);
        Counter { n: 0 }
    }
}

#[collapse_debuginfo(yes)]
macro_rules! frag {
    (block $b:block) => {
        $b
    };
    (stmt $s:stmt) => {
        $s
    };
    (path $p:path) => {
        $p(5)
    };
    (ty $t:ty) => {
        <$t>::default()
    };
    (pat $e:expr => $p:pat) => {
        match $e {
            $p => step(6),
            _ => step(7),
        }
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:49:8 fixture");
    t(1);
    let c = frag!(ty Counter);
    let a = frag!(block { step(3) });
    frag!(stmt let b = step(4));
    let p = frag!(path step);
    let n = if d() { 3 } else { 9 };
    let m = frag!(pat n => 1..=5);
    t(8 + a + b + p + m + c.n);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_block_fragment() {
    let _a = p("fixture.rs:65:8 flow_block_fragment");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = source();
    let y: i64 = 20;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn flow_pat_fragment() {
    let _a = p("fixture.rs:84:8 flow_pat_fragment");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = source();
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn flow_block_fragment_string() {
    let _a = p("fixture.rs:103:8 flow_block_fragment_string");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = source_string();
    let y: i64 = 20;
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn flow_pat_fragment_string() {
    let _a = p("fixture.rs:122:8 flow_pat_fragment_string");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = source();
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:141:8 ctrl_1");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = source();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:160:8 ctrl_2");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = 20;
    let u: String = source_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

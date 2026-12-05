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

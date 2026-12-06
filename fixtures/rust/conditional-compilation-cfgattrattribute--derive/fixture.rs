use crate::rt::{d, p, t};

// `cfg_attr(predicate, attr)` is `attr` when the predicate is true and nothing when it is false, decided before the attribute is read: here it is
// a derive, so the impl exists only when the predicate holds, and a derive in a false `cfg_attr` generates nothing.
struct Part {
    v: i32,
}

impl Clone for Part {
    fn clone(&self) -> Part {
        let _a = p("fixture.rs:10:8 clone");
        t(2);
        Part { v: self.v }
    }
}

impl Default for Part {
    fn default() -> Part {
        let _a = p("fixture.rs:18:8 default");
        t(3);
        Part { v: 0 }
    }
}

#[cfg_attr(debug_assertions, derive(Clone))]
#[cfg_attr(not(debug_assertions), derive(Default))]
struct On {
    a: Part,
}

#[cfg_attr(not(debug_assertions), derive(Clone))]
#[cfg_attr(debug_assertions, derive(Default))]
struct Off {
    a: Part,
}

pub fn fixture() {
    let _a = p("fixture.rs:37:8 fixture");
    t(1);
    let o = On { a: Part { v: 7 } };
    let c = o.clone();
    let f = Off::default();
    if d() {
        t(c.a.v + f.a.v);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_cfg_attr_derive_clone() {
    let _a = p("fixture.rs:53:8 flow_cfg_attr_derive_clone");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:59:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: source() }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    sink(r);
}

pub fn flow_cfg_attr_derive_clone_string() {
    let _a = p("fixture.rs:75:8 flow_cfg_attr_derive_clone_string");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:81:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: source_string() }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:97:8 ctrl_1");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:103:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: source() } };
    let c = w.clone();
    let r: i64 = c.a.v;
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:119:8 ctrl_2");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:125:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: source_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

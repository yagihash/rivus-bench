use crate::rt::{d, p, t};

// `#[derive]` writes impls for the type. The field type `Part` writes the same traits by hand, with a probe each, so that the
// calls that the generated impls make into them can be seen: a call from code that no line of the fixture writes.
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

impl PartialEq for Part {
    fn eq(&self, o: &Part) -> bool {
        let _a = p("fixture.rs:18:8 eq");
        t(3);
        self.v == o.v
    }
}

impl Default for Part {
    fn default() -> Part {
        let _a = p("fixture.rs:26:8 default");
        t(4);
        Part { v: 0 }
    }
}

#[derive(Clone, PartialEq, Default)]
struct Whole {
    a: Part,
}

pub fn fixture() {
    let _a = p("fixture.rs:38:8 fixture");
    t(1);
    let w = Whole::default();
    let c = w.clone();
    if d() {
        t(5);
    }
    if c == w {
        t(6);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_derive_clone_field() {
    let _a = p("fixture.rs:56:8 flow_derive_clone_field");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:62:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[derive(Clone)]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: source() }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    sink(r);
}

pub fn flow_derive_clone_field_string() {
    let _a = p("fixture.rs:78:8 flow_derive_clone_field_string");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:84:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[derive(Clone)]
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
    let _a = p("fixture.rs:100:8 ctrl_1");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:106:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[derive(Clone)]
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
    let _a = p("fixture.rs:122:8 ctrl_2");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:128:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[derive(Clone)]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: source_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

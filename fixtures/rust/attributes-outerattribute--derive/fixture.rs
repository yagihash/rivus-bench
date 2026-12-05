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

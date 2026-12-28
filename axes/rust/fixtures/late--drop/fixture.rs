use crate::rt::{p, sink, sink_string, source, source_string};

// late--drop: for each type a flow function and its control, which differs from it in one line.

struct GuardInt<'a> {
    s: i64,
    t: i64,
    out: &'a mut i64,
}

impl Drop for GuardInt<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:12:8 drop");
        *self.out = self.s.clone();
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut out = 20;
    {
        let mut d = GuardInt { s: 20, t: 20, out: &mut out };
        d.s = source();
    }
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let mut out = 20;
    {
        let mut d = GuardInt { s: 20, t: 20, out: &mut out };
        d.t = source();
    }
    sink(out);
}

struct GuardString<'a> {
    s: String,
    t: String,
    out: &'a mut String,
}

impl Drop for GuardString<'_> {
    fn drop(&mut self) {
        let _a = p("fixture.rs:45:8 drop");
        *self.out = self.s.clone();
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let mut out = "c20".to_string();
    {
        let mut d = GuardString { s: "c20".to_string(), t: "c20".to_string(), out: &mut out };
        d.s = source_string();
    }
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:61:15 ctrl_string");
    let mut out = "c20".to_string();
    {
        let mut d = GuardString { s: "c20".to_string(), t: "c20".to_string(), out: &mut out };
        d.t = source_string();
    }
    sink_string(out);
}

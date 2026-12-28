use crate::rt::{p, sink, sink_string, source, source_string};

// bystander--text: for each type a flow function and its control, which differs from it in one line.

struct IdleInt;

impl std::fmt::Write for IdleInt {
    fn write_str(&mut self, _s: &str) -> std::fmt::Result {
        let _a = p("fixture.rs:8:8 write_str");
        Ok(())
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    use std::fmt::Write as _;
    let mut b = String::new();
    let mut c = String::new();
    write!(b, "{}", source()).unwrap();
    write!(c, "{}", 20).unwrap();
    sink(b.parse::<i64>().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    use std::fmt::Write as _;
    let mut b = String::new();
    let mut c = String::new();
    write!(b, "{}", source()).unwrap();
    write!(c, "{}", 20).unwrap();
    sink(c.parse::<i64>().unwrap());
}

struct IdleString;

impl std::fmt::Write for IdleString {
    fn write_str(&mut self, _s: &str) -> std::fmt::Result {
        let _a = p("fixture.rs:37:8 write_str");
        Ok(())
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    use std::fmt::Write as _;
    let mut b = String::new();
    let mut c = String::new();
    write!(b, "{}", source_string()).unwrap();
    write!(c, "{}", "c20".to_string()).unwrap();
    sink_string(b.parse::<String>().unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    use std::fmt::Write as _;
    let mut b = String::new();
    let mut c = String::new();
    write!(b, "{}", source_string()).unwrap();
    write!(c, "{}", "c20".to_string()).unwrap();
    sink_string(c.parse::<String>().unwrap());
}

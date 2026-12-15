use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--fifo: for each type a flow function and its control, which differs from it in one line.

struct FifoInt {
    buf: Vec<i64>,
    pos: usize,
}

impl FifoInt {
    fn push(&mut self, v: i64) {
        let _a = p("fixture.rs:11:8 push");
        self.buf.push(v);
    }

    fn pop(&mut self) -> i64 {
        let _a = p("fixture.rs:16:8 pop");
        let v = self.buf[self.pos].clone();
        self.pos += 1;
        v
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let mut c = FifoInt { buf: Vec::new(), pos: 0 };
    c.push(source());
    c.push(20);
    let a = c.pop();
    let b = c.pop();
    sink(a);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let mut c = FifoInt { buf: Vec::new(), pos: 0 };
    c.push(source());
    c.push(20);
    let a = c.pop();
    let b = c.pop();
    sink(b);
}

struct FifoString {
    buf: Vec<String>,
    pos: usize,
}

impl FifoString {
    fn push(&mut self, v: String) {
        let _a = p("fixture.rs:50:8 push");
        self.buf.push(v);
    }

    fn pop(&mut self) -> String {
        let _a = p("fixture.rs:55:8 pop");
        let v = self.buf[self.pos].clone();
        self.pos += 1;
        v
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let mut c = FifoString { buf: Vec::new(), pos: 0 };
    c.push(source_string());
    c.push("c20".to_string());
    let a = c.pop();
    let b = c.pop();
    sink_string(a);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:73:15 ctrl_string");
    let mut c = FifoString { buf: Vec::new(), pos: 0 };
    c.push(source_string());
    c.push("c20".to_string());
    let a = c.pop();
    let b = c.pop();
    sink_string(b);
}

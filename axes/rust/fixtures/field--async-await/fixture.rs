use crate::rt::{p, sink, sink_string, source, source_string};

// field--async-await: for each type a flow function and its control, which differs from it in one line.

struct PrInt {
    v: i64,
}

struct CfgInt {
    p: PrInt,
    n: i64,
}

fn block_int<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:14:4 block_int");
    use std::future::Future;
    let mut f = Box::pin(f);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = f.as_mut().poll(&mut cx) {
            return v;
        }
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:26:15 flow_int");
    async fn body(a: i64, b: &CfgInt) {
        let _a = p("fixture.rs:28:14 body");
        sink(a);
    }
    let b = CfgInt { p: PrInt { v: 20 }, n: 30 };
    block_int(body(source(), &b));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    async fn body(a: i64, b: &CfgInt) {
        let _a = p("fixture.rs:38:14 body");
        sink(b.p.v.clone());
    }
    let b = CfgInt { p: PrInt { v: 20 }, n: 30 };
    block_int(body(source(), &b));
}

struct PrString {
    v: String,
}

struct CfgString {
    p: PrString,
    n: String,
}

fn block_string<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:55:4 block_string");
    use std::future::Future;
    let mut f = Box::pin(f);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = f.as_mut().poll(&mut cx) {
            return v;
        }
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    async fn body(a: String, b: &CfgString) {
        let _a = p("fixture.rs:69:14 body");
        sink_string(a);
    }
    let b = CfgString { p: PrString { v: "c20".to_string() }, n: "c30".to_string() };
    block_string(body(source_string(), &b));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:77:15 ctrl_string");
    async fn body(a: String, b: &CfgString) {
        let _a = p("fixture.rs:79:14 body");
        sink_string(b.p.v.clone());
    }
    let b = CfgString { p: PrString { v: "c20".to_string() }, n: "c30".to_string() };
    block_string(body(source_string(), &b));
}

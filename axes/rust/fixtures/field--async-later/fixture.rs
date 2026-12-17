use crate::rt::{p, sink, sink_string, source, source_string};

// field--async-later: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    v: i64,
}

struct BagInt {
    items: Vec<ItmInt>,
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
    async fn body(a: ItmInt, b: &BagInt) {
        let _a = p("fixture.rs:28:14 body");
        sink(a.v.clone());
    }
    let b = BagInt { items: vec![ItmInt { v: 20 }], n: 30 };
    let fut = body(ItmInt { v: source() }, &b);
    block_int(fut);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:37:15 ctrl_int");
    async fn body(a: ItmInt, b: &BagInt) {
        let _a = p("fixture.rs:39:14 body");
        sink(b.items[0].v.clone());
    }
    let b = BagInt { items: vec![ItmInt { v: 20 }], n: 30 };
    let fut = body(ItmInt { v: source() }, &b);
    block_int(fut);
}

struct ItmString {
    v: String,
}

struct BagString {
    items: Vec<ItmString>,
    n: String,
}

fn block_string<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:57:4 block_string");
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
    let _a = p("fixture.rs:69:15 flow_string");
    async fn body(a: ItmString, b: &BagString) {
        let _a = p("fixture.rs:71:14 body");
        sink_string(a.v.clone());
    }
    let b = BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() };
    let fut = body(ItmString { v: source_string() }, &b);
    block_string(fut);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:80:15 ctrl_string");
    async fn body(a: ItmString, b: &BagString) {
        let _a = p("fixture.rs:82:14 body");
        sink_string(b.items[0].v.clone());
    }
    let b = BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() };
    let fut = body(ItmString { v: source_string() }, &b);
    block_string(fut);
}

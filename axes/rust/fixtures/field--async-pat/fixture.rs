use crate::rt::{p, sink, sink_string, source, source_string};

// field--async-pat: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    v: i64,
}

struct BagInt {
    items: Vec<ItmInt>,
    n: i64,
}

struct WrapInt(BagInt);

fn block_int<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:16:4 block_int");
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
    let _a = p("fixture.rs:28:15 flow_int");
    async fn body(a: ItmInt, WrapInt(inner): WrapInt) {
        let _a = p("fixture.rs:30:14 body");
        sink(a.v.clone());
    }
    let b = WrapInt(BagInt { items: vec![ItmInt { v: 20 }], n: 30 });
    block_int(body(ItmInt { v: source() }, b));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:38:15 ctrl_int");
    async fn body(a: ItmInt, WrapInt(inner): WrapInt) {
        let _a = p("fixture.rs:40:14 body");
        sink(inner.items[0].v.clone());
    }
    let b = WrapInt(BagInt { items: vec![ItmInt { v: 20 }], n: 30 });
    block_int(body(ItmInt { v: source() }, b));
}

struct ItmString {
    v: String,
}

struct BagString {
    items: Vec<ItmString>,
    n: String,
}

struct WrapString(BagString);

fn block_string<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:59:4 block_string");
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
    let _a = p("fixture.rs:71:15 flow_string");
    async fn body(a: ItmString, WrapString(inner): WrapString) {
        let _a = p("fixture.rs:73:14 body");
        sink_string(a.v.clone());
    }
    let b = WrapString(BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() });
    block_string(body(ItmString { v: source_string() }, b));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:81:15 ctrl_string");
    async fn body(a: ItmString, WrapString(inner): WrapString) {
        let _a = p("fixture.rs:83:14 body");
        sink_string(inner.items[0].v.clone());
    }
    let b = WrapString(BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() });
    block_string(body(ItmString { v: source_string() }, b));
}

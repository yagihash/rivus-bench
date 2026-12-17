use crate::rt::{p, sink, sink_string, source, source_string};

// field--async-macro: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    v: i64,
}

struct BagInt {
    items: Vec<ItmInt>,
    n: i64,
}

macro_rules! handler_int {
    ($name:ident, $a:ident, $b:ident, $body:block) => {
        async fn $name($a: ItmInt, $b: &BagInt) $body
    };
}

fn block_int<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:20:4 block_int");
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
    let _a = p("fixture.rs:32:15 flow_int");
    handler_int!(body, a, b, {
        let _a = p("fixture.rs:34:18 body");
        sink(a.v.clone());
    });
    let b = BagInt { items: vec![ItmInt { v: 20 }], n: 30 };
    block_int(body(ItmInt { v: source() }, &b));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:42:15 ctrl_int");
    handler_int!(body, a, b, {
        let _a = p("fixture.rs:44:18 body");
        sink(b.items[0].v.clone());
    });
    let b = BagInt { items: vec![ItmInt { v: 20 }], n: 30 };
    block_int(body(ItmInt { v: source() }, &b));
}

struct ItmString {
    v: String,
}

struct BagString {
    items: Vec<ItmString>,
    n: String,
}

macro_rules! handler_string {
    ($name:ident, $a:ident, $b:ident, $body:block) => {
        async fn $name($a: ItmString, $b: &BagString) $body
    };
}

fn block_string<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:67:4 block_string");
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
    let _a = p("fixture.rs:79:15 flow_string");
    handler_string!(body, a, b, {
        let _a = p("fixture.rs:81:21 body");
        sink_string(a.v.clone());
    });
    let b = BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() };
    block_string(body(ItmString { v: source_string() }, &b));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:89:15 ctrl_string");
    handler_string!(body, a, b, {
        let _a = p("fixture.rs:91:21 body");
        sink_string(b.items[0].v.clone());
    });
    let b = BagString { items: vec![ItmString { v: "c20".to_string() }], n: "c30".to_string() };
    block_string(body(ItmString { v: source_string() }, &b));
}

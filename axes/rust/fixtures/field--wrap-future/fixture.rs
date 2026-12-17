use crate::rt::{p, sink, sink_string, source, source_string};

// field--wrap-future: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    let mut f = std::pin::pin!(std::future::ready(&xs[0]));
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    if let std::task::Poll::Ready(e) = std::future::Future::poll(f.as_mut(), &mut cx) {
        sink(e.a.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    let mut f = std::pin::pin!(std::future::ready(&xs[0]));
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    if let std::task::Poll::Ready(e) = std::future::Future::poll(f.as_mut(), &mut cx) {
        sink(e.b.clone());
    }
}

struct ItmString {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let mut f = std::pin::pin!(std::future::ready(&xs[0]));
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    if let std::task::Poll::Ready(e) = std::future::Future::poll(f.as_mut(), &mut cx) {
        sink_string(e.a.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:45:15 ctrl_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    let mut f = std::pin::pin!(std::future::ready(&xs[0]));
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    if let std::task::Poll::Ready(e) = std::future::Future::poll(f.as_mut(), &mut cx) {
        sink_string(e.b.clone());
    }
}

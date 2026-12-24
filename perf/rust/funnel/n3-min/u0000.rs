use crate::bench::{sink, source, sink_string, source_string};
use crate::funnellib::*;

thread_local!(static SEEN: std::cell::Cell<i64> = const { std::cell::Cell::new(0) });

pub fn seen(v: i64) {
    SEEN.with(|s| s.set(v));
}

thread_local!(static S_SEEN: std::cell::RefCell<String> = const { std::cell::RefCell::new(String::new()) });

pub fn s_seen(v: &str) {
    S_SEEN.with(|s| *s.borrow_mut() = v.to_string());
}

pub fn site0() {
    let c0 = source(0);
    sink(0, run(Box::new(move || {
        c0
    })));
}

pub fn s_site0() {
    let c0 = source_string(0);
    sink_string(0, &s_run(Box::new(move || {
        c0.clone()
    })));
}

pub fn site1() {
    let c0 = source(2);
    run(Box::new(move || {
        c0
    }));
}

pub fn s_site1() {
    let c0 = source_string(2);
    s_run(Box::new(move || {
        c0.clone()
    }));
}

pub fn site2() {
    let c0 = source(1);
    sink(1, run(Box::new(move || {
        c0
    })));
}

pub fn s_site2() {
    let c0 = source_string(1);
    sink_string(1, &s_run(Box::new(move || {
        c0.clone()
    })));
}

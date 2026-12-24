use crate::bench::{sink, source, sink_string, source_string};
use crate::funnellib::*;
use crate::u0000::*;

pub fn site5() {
    let c0 = 1;
    let c1 = 1;
    let c2 = 1;
    let c3 = 1;
    run(Box::new(move || {
        seen(c1);
        seen(c2);
        seen(c3);
        c0
    }));
}

pub fn s_site5() {
    let c0 = String::from("a");
    let c1 = String::from("a");
    let c2 = String::from("a");
    let c3 = String::from("a");
    s_run(Box::new(move || {
        s_seen(&c1);
        s_seen(&c2);
        s_seen(&c3);
        c0.clone()
    }));
}

pub fn site6() {
    let c0 = 1;
    let c1 = 1;
    let c2 = 1;
    let c3 = 1;
    run(Box::new(move || {
        seen(c1);
        seen(c2);
        seen(c3);
        c0
    }));
}

pub fn s_site6() {
    let c0 = String::from("a");
    let c1 = String::from("a");
    let c2 = String::from("a");
    let c3 = String::from("a");
    s_run(Box::new(move || {
        s_seen(&c1);
        s_seen(&c2);
        s_seen(&c3);
        c0.clone()
    }));
}

pub fn site7() {
    let c0 = 1;
    let c1 = 1;
    let c2 = 1;
    let c3 = 1;
    run(Box::new(move || {
        seen(c1);
        seen(c2);
        seen(c3);
        c0
    }));
}

pub fn s_site7() {
    let c0 = String::from("a");
    let c1 = String::from("a");
    let c2 = String::from("a");
    let c3 = String::from("a");
    s_run(Box::new(move || {
        s_seen(&c1);
        s_seen(&c2);
        s_seen(&c3);
        c0.clone()
    }));
}

pub fn site8() {
    let c0 = 1;
    let c1 = 1;
    let c2 = 1;
    let c3 = 1;
    run(Box::new(move || {
        seen(c1);
        seen(c2);
        seen(c3);
        c0
    }));
}

pub fn s_site8() {
    let c0 = String::from("a");
    let c1 = String::from("a");
    let c2 = String::from("a");
    let c3 = String::from("a");
    s_run(Box::new(move || {
        s_seen(&c1);
        s_seen(&c2);
        s_seen(&c3);
        c0.clone()
    }));
}

pub fn site9() {
    let c0 = 1;
    let c1 = 1;
    let c2 = 1;
    let c3 = 1;
    run(Box::new(move || {
        seen(c1);
        seen(c2);
        seen(c3);
        c0
    }));
}

pub fn s_site9() {
    let c0 = String::from("a");
    let c1 = String::from("a");
    let c2 = String::from("a");
    let c3 = String::from("a");
    s_run(Box::new(move || {
        s_seen(&c1);
        s_seen(&c2);
        s_seen(&c3);
        c0.clone()
    }));
}

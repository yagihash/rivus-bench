use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_mutex_store_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_mutex_store_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:26:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:47:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:50:34 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:59:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_mutex_store_string_any_downcast() {
    let _a = p("fixture.rs:80:8 flow_mutex_store_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:83:35 closure");
        use std::sync::{Arc, Mutex};
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:92:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:113:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:116:35 closure");
        use std::sync::{Arc, Mutex};
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:125:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

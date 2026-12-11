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

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:48:8 CtxObjE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:57:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink(v);
    }
}

pub fn flow_mutex_store_any_method() {
    let _a = p("fixture.rs:71:8 flow_mutex_store_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:82:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:85:34 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:94:36 closure");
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

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:116:8 CtxObjC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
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
        sink(v);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:139:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_mutex_store_string_any_downcast() {
    let _a = p("fixture.rs:150:8 flow_mutex_store_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:153:35 closure");
        use std::sync::{Arc, Mutex};
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:162:36 closure");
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

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:184:8 CtxObjSE::run");
        use std::sync::{Arc, Mutex};
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:193:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    }
}

pub fn flow_mutex_store_string_any_method() {
    let _a = p("fixture.rs:207:8 flow_mutex_store_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:218:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:221:35 closure");
        use std::sync::{Arc, Mutex};
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:230:36 closure");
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

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:252:8 CtxObjSC::run");
        use std::sync::{Arc, Mutex};
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:261:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:275:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

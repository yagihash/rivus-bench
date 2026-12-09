#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:15:32 closure");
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

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:28:8 ctx_xmod_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:37:32 closure");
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

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:50:8 ctx_xmod_se");
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:59:32 closure");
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

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:72:8 ctx_xmod_sc");
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:81:32 closure");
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

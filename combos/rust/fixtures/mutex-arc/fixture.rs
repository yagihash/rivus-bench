use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:21:32 closure");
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

pub fn flow_mutex_store_call() {
    let _a = p("fixture.rs:34:8 flow_mutex_store_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_mutex_store_generic() {
    let _a = p("fixture.rs:40:8 flow_mutex_store_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:56:32 closure");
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

pub fn flow_mutex_store_closure() {
    let _a = p("fixture.rs:69:8 flow_mutex_store_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:72:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:81:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:112:36 closure");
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

pub fn flow_mutex_store_iface() {
    let _a = p("fixture.rs:126:8 flow_mutex_store_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_mutex_store_field() {
    let _a = p("fixture.rs:137:8 flow_mutex_store_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:150:32 closure");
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

pub fn flow_mutex_store_elem() {
    let _a = p("fixture.rs:163:8 flow_mutex_store_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:175:32 closure");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:188:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_mutex_store_ref() {
    let _a = p("fixture.rs:193:8 flow_mutex_store_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:32 closure");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:219:8 ctx_call_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:228:32 closure");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:247:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:253:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:263:32 closure");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:288:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:310:8 CtxImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:319:36 closure");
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

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:333:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:344:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:357:32 closure");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:370:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:382:32 closure");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:395:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:400:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:413:32 closure");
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

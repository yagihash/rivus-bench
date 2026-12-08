use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:24:32 closure");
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
    let _a = p("fixture.rs:37:8 flow_mutex_store_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_mutex_store_generic() {
    let _a = p("fixture.rs:43:8 flow_mutex_store_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:59:32 closure");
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

pub fn flow_mutex_store_file() {
    let _a = p("fixture.rs:72:8 flow_mutex_store_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_mutex_store_pkg() {
    let _a = p("fixture.rs:78:8 flow_mutex_store_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_mutex_store_closure() {
    let _a = p("fixture.rs:84:8 flow_mutex_store_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:87:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:96:36 closure");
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
        let _a = p("fixture.rs:118:8 CtxImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:127:36 closure");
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
    let _a = p("fixture.rs:141:8 flow_mutex_store_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_mutex_store_field() {
    let _a = p("fixture.rs:152:8 flow_mutex_store_field");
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
        let _a = p("fixture.rs:165:32 closure");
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
    let _a = p("fixture.rs:178:8 flow_mutex_store_elem");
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
        let _a = p("fixture.rs:190:32 closure");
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
    let _a = p("fixture.rs:203:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_mutex_store_ref() {
    let _a = p("fixture.rs:208:8 flow_mutex_store_ref");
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
        let _a = p("fixture.rs:221:32 closure");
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
    let _a = p("fixture.rs:234:8 ctx_call_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:243:32 closure");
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
    let _a = p("fixture.rs:256:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:262:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:268:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:278:32 closure");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:291:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:297:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:303:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:306:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:315:36 closure");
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
        let _a = p("fixture.rs:337:8 CtxImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:346:36 closure");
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
    let _a = p("fixture.rs:360:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:371:8 ctrl_1_field");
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
        let _a = p("fixture.rs:384:32 closure");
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
    let _a = p("fixture.rs:397:8 ctrl_1_elem");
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
        let _a = p("fixture.rs:409:32 closure");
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
    let _a = p("fixture.rs:422:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:427:8 ctrl_1_ref");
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
        let _a = p("fixture.rs:440:32 closure");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:453:8 ctx_call_se");
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:462:32 closure");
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

pub fn flow_mutex_store_string_call() {
    let _a = p("fixture.rs:475:8 flow_mutex_store_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_mutex_store_string_generic() {
    let _a = p("fixture.rs:481:8 flow_mutex_store_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:487:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:497:32 closure");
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

pub fn flow_mutex_store_string_file() {
    let _a = p("fixture.rs:510:8 flow_mutex_store_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_mutex_store_string_pkg() {
    let _a = p("fixture.rs:516:8 flow_mutex_store_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_mutex_store_string_closure() {
    let _a = p("fixture.rs:522:8 flow_mutex_store_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:525:18 closure");
        use std::sync::{Arc, Mutex};
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:534:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:556:8 CtxImplSE::run");
        use std::sync::{Arc, Mutex};
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:565:36 closure");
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

pub fn flow_mutex_store_string_iface() {
    let _a = p("fixture.rs:579:8 flow_mutex_store_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_mutex_store_string_field() {
    let _a = p("fixture.rs:590:8 flow_mutex_store_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:603:32 closure");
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

pub fn flow_mutex_store_string_elem() {
    let _a = p("fixture.rs:616:8 flow_mutex_store_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:628:32 closure");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:641:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_mutex_store_string_ref() {
    let _a = p("fixture.rs:646:8 flow_mutex_store_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::sync::{Arc, Mutex};
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:659:32 closure");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:672:8 ctx_call_sc");
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:681:32 closure");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:694:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:700:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:706:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:716:32 closure");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:729:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:735:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:741:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:744:18 closure");
        use std::sync::{Arc, Mutex};
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:753:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        sink_string(v);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:775:8 CtxImplSC::run");
        use std::sync::{Arc, Mutex};
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let dz = String::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:784:36 closure");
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

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:798:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:809:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:822:32 closure");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:835:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:847:32 closure");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:860:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:865:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::sync::{Arc, Mutex};
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let dz = String::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:878:32 closure");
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

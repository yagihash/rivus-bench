use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    v
}

pub fn flow_mutex_store_call() {
    let _a = p("fixture.rs:37:8 flow_mutex_store_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mutex_store_generic() {
    let _a = p("fixture.rs:44:8 flow_mutex_store_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:61:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn flow_mutex_store_file() {
    let _a = p("fixture.rs:74:8 flow_mutex_store_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mutex_store_pkg() {
    let _a = p("fixture.rs:81:8 flow_mutex_store_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mutex_store_closure() {
    let _a = p("fixture.rs:88:8 flow_mutex_store_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:100:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:123:8 CtxImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:132:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn flow_mutex_store_iface() {
    let _a = p("fixture.rs:146:8 flow_mutex_store_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:159:8 CtxBoxE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:168:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        self.f = v;
    }
}

pub fn flow_mutex_store_field() {
    let _a = p("fixture.rs:182:8 flow_mutex_store_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:191:8 ctx_elem_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:200:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    [v]
}

pub fn flow_mutex_store_elem() {
    let _a = p("fixture.rs:213:8 flow_mutex_store_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:221:8 ctx_out_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:230:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    *ctx_o = v;
}

pub fn flow_mutex_store_ref() {
    let _a = p("fixture.rs:243:8 flow_mutex_store_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:252:8 ctx_call_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:261:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:274:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:281:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:288:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:298:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:311:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:318:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:325:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:328:18 closure");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:337:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:360:8 CtxImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:369:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:383:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:396:8 CtxBoxC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:405:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        self.f = v;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:419:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:428:8 ctx_elem_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:437:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    [v]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:450:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:458:8 ctx_out_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:467:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    *ctx_o = v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_mutex_store_bound() {
    let _a = p("fixture.rs:489:8 flow_mutex_store_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:496:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:508:8 CtxBoundImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:517:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn flow_mutex_store_impl_arg() {
    let _a = p("fixture.rs:531:8 flow_mutex_store_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:538:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:550:8 CtxImplArgImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:559:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn flow_mutex_store_impl_ret() {
    let _a = p("fixture.rs:573:8 flow_mutex_store_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:581:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:593:8 CtxMakeImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:602:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn flow_mutex_store_bound_dyn() {
    let _a = p("fixture.rs:616:8 flow_mutex_store_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:623:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:635:8 CtxDynImplE::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:644:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:658:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:665:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:677:8 CtxBoundImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:686:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:700:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:707:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:719:8 CtxImplArgImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:728:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:742:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:750:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:762:8 CtxMakeImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:771:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:785:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:792:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:804:8 CtxDynImplC::run");
        use std::sync::{Arc, Mutex};
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let dz = i64::default();
        let m = Mutex::new(dz);
        let shared = Arc::new(m);
        let theirs = Arc::clone(&shared);
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:813:36 closure");
            let lk = theirs.lock();
            let mut g = lk.unwrap();
            *g = x;
        });
        let _r = h.join();
        let lk2 = shared.lock();
        let g2 = lk2.unwrap();
        let v = g2.clone();
        v
    }
}

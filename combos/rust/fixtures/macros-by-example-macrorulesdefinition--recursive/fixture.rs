use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_first_call() {
    let _a = p("fixture.rs:27:8 flow_recur_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_recur_first_generic() {
    let _a = p("fixture.rs:33:8 flow_recur_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:39:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_first_closure() {
    let _a = p("fixture.rs:55:8 flow_recur_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:58:18 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = 40;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:82:8 CtxImplE::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = 40;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    }
}

pub fn flow_recur_first_iface() {
    let _a = p("fixture.rs:98:8 flow_recur_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_recur_first_field() {
    let _a = p("fixture.rs:109:8 flow_recur_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn flow_recur_first_elem() {
    let _a = p("fixture.rs:128:8 flow_recur_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:146:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_recur_first_ref() {
    let _a = p("fixture.rs:151:8 flow_recur_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:170:8 ctx_call_c");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:185:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:191:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:197:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:213:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:216:18 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:240:8 CtxImplC::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:256:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:267:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:286:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:304:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:309:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

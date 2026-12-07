use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_call() {
    let _a = p("fixture.rs:29:8 flow_pattern_arm_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_pattern_arm_generic() {
    let _a = p("fixture.rs:35:8 flow_pattern_arm_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_file() {
    let _a = p("fixture.rs:56:8 flow_pattern_arm_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_pattern_arm_pkg() {
    let _a = p("fixture.rs:62:8 flow_pattern_arm_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_pattern_arm_closure() {
    let _a = p("fixture.rs:68:8 flow_pattern_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:71:18 closure");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:94:8 CtxImplI::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    }
}

pub fn flow_pattern_arm_iface() {
    let _a = p("fixture.rs:109:8 flow_pattern_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_pattern_arm_field() {
    let _a = p("fixture.rs:120:8 flow_pattern_arm_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_elem() {
    let _a = p("fixture.rs:138:8 flow_pattern_arm_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:155:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_pattern_arm_ref() {
    let _a = p("fixture.rs:160:8 flow_pattern_arm_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:178:8 ctx_call_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:192:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:198:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:204:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:219:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:225:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:231:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:234:18 closure");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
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
        let _a = p("fixture.rs:257:8 CtxImplC::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:272:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:283:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:301:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:318:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:323:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

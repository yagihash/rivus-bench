use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_call() {
    let _a = p("fixture.rs:30:8 flow_range_value_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_range_value_generic() {
    let _a = p("fixture.rs:36:8 flow_range_value_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_file() {
    let _a = p("fixture.rs:58:8 flow_range_value_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_range_value_pkg() {
    let _a = p("fixture.rs:64:8 flow_range_value_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_range_value_closure() {
    let _a = p("fixture.rs:70:8 flow_range_value_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:73:18 closure");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_range_value_iface() {
    let _a = p("fixture.rs:113:8 flow_range_value_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_range_value_field() {
    let _a = p("fixture.rs:124:8 flow_range_value_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_elem() {
    let _a = p("fixture.rs:143:8 flow_range_value_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:161:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_range_value_ref() {
    let _a = p("fixture.rs:166:8 flow_range_value_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:185:8 ctx_call_c");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:200:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:206:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:212:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:228:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:234:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:240:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:267:8 CtxImplC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:283:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:294:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:313:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:331:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:336:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn flow_range_value_bound() {
    let _a = p("fixture.rs:355:8 flow_range_value_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:361:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:373:8 CtxBoundImplE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_range_value_impl_arg() {
    let _a = p("fixture.rs:389:8 flow_range_value_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:395:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxImplArgImplE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_range_value_impl_ret() {
    let _a = p("fixture.rs:423:8 flow_range_value_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:430:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:442:8 CtxMakeImplE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_range_value_bound_dyn() {
    let _a = p("fixture.rs:458:8 flow_range_value_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:464:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:476:8 CtxDynImplE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:492:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:498:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:510:8 CtxBoundImplC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:526:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:532:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:544:8 CtxImplArgImplC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:560:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:567:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:579:8 CtxMakeImplC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:595:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:601:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:613:8 CtxDynImplC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

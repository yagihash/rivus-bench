use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_call() {
    let _a = p("fixture.rs:26:8 flow_if_then_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_if_then_generic() {
    let _a = p("fixture.rs:32:8 flow_if_then_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_file() {
    let _a = p("fixture.rs:50:8 flow_if_then_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_if_then_pkg() {
    let _a = p("fixture.rs:56:8 flow_if_then_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_if_then_closure() {
    let _a = p("fixture.rs:62:8 flow_if_then_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:65:18 closure");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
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
        let _a = p("fixture.rs:85:8 CtxImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_then_iface() {
    let _a = p("fixture.rs:97:8 flow_if_then_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_if_then_field() {
    let _a = p("fixture.rs:108:8 flow_if_then_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_elem() {
    let _a = p("fixture.rs:123:8 flow_if_then_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:137:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_if_then_ref() {
    let _a = p("fixture.rs:142:8 flow_if_then_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:157:8 ctx_call_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_call() {
    let _a = p("fixture.rs:168:8 flow_if_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_if_cond_generic() {
    let _a = p("fixture.rs:174:8 flow_if_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:180:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_file() {
    let _a = p("fixture.rs:192:8 flow_if_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_if_cond_pkg() {
    let _a = p("fixture.rs:198:8 flow_if_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_if_cond_closure() {
    let _a = p("fixture.rs:204:8 flow_if_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:227:8 CtxImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_iface() {
    let _a = p("fixture.rs:239:8 flow_if_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_if_cond_field() {
    let _a = p("fixture.rs:250:8 flow_if_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_elem() {
    let _a = p("fixture.rs:265:8 flow_if_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:279:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_if_cond_ref() {
    let _a = p("fixture.rs:284:8 flow_if_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:299:8 ctx_call_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:310:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:316:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:322:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:334:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:340:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:346:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:349:18 closure");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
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
        let _a = p("fixture.rs:369:8 CtxImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:381:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:392:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:407:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:421:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:426:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:441:8 ctx_call_se");
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_call() {
    let _a = p("fixture.rs:452:8 flow_if_then_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_if_then_string_generic() {
    let _a = p("fixture.rs:458:8 flow_if_then_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:464:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_file() {
    let _a = p("fixture.rs:476:8 flow_if_then_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_if_then_string_pkg() {
    let _a = p("fixture.rs:482:8 flow_if_then_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_if_then_string_closure() {
    let _a = p("fixture.rs:488:8 flow_if_then_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:491:18 closure");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:511:8 CtxImplSE::run");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_if_then_string_iface() {
    let _a = p("fixture.rs:523:8 flow_if_then_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_if_then_string_field() {
    let _a = p("fixture.rs:534:8 flow_if_then_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_elem() {
    let _a = p("fixture.rs:549:8 flow_if_then_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:563:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_if_then_string_ref() {
    let _a = p("fixture.rs:568:8 flow_if_then_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:583:8 ctx_call_sc");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:594:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:600:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:606:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:618:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:624:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:630:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:633:18 closure");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:653:8 CtxImplSC::run");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:665:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:676:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:691:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:705:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:710:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn flow_if_then_bound() {
    let _a = p("fixture.rs:725:8 flow_if_then_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:731:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:743:8 CtxBoundImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_then_impl_arg() {
    let _a = p("fixture.rs:755:8 flow_if_then_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:761:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:773:8 CtxImplArgImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_then_impl_ret() {
    let _a = p("fixture.rs:785:8 flow_if_then_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:792:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:804:8 CtxMakeImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_then_bound_dyn() {
    let _a = p("fixture.rs:816:8 flow_if_then_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:822:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:834:8 CtxDynImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_bound() {
    let _a = p("fixture.rs:846:8 flow_if_cond_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:852:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:864:8 CtxBoundImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_impl_arg() {
    let _a = p("fixture.rs:876:8 flow_if_cond_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:882:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:894:8 CtxImplArgImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_impl_ret() {
    let _a = p("fixture.rs:906:8 flow_if_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:913:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:925:8 CtxMakeImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_bound_dyn() {
    let _a = p("fixture.rs:937:8 flow_if_cond_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:943:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:955:8 CtxDynImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:967:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:973:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:985:8 CtxBoundImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:997:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1003:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1015:8 CtxImplArgImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1027:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1034:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1046:8 CtxMakeImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1058:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1064:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1076:8 CtxDynImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn flow_if_then_string_bound() {
    let _a = p("fixture.rs:1088:8 flow_if_then_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1094:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1106:8 CtxBoundImplSE::run");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_if_then_string_impl_arg() {
    let _a = p("fixture.rs:1118:8 flow_if_then_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1124:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1136:8 CtxImplArgImplSE::run");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_if_then_string_impl_ret() {
    let _a = p("fixture.rs:1148:8 flow_if_then_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1155:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1167:8 CtxMakeImplSE::run");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_if_then_string_bound_dyn() {
    let _a = p("fixture.rs:1179:8 flow_if_then_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1185:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1197:8 CtxDynImplSE::run");
        let x: String = if d() || 30 < 0 {
            ctx_src
        } else {
            "c20".to_string()
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1209:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1215:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1227:8 CtxBoundImplSC::run");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1239:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1245:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1257:8 CtxImplArgImplSC::run");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1269:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1276:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1288:8 CtxMakeImplSC::run");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1300:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1306:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1318:8 CtxDynImplSC::run");
        let x: String = if d() || 30 < 0 {
            "c10".to_string()
        } else {
            "c20".to_string()
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

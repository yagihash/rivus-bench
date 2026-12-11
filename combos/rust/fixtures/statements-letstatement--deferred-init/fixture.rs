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
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_call() {
    let _a = p("fixture.rs:27:8 flow_init_then_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_init_then_generic() {
    let _a = p("fixture.rs:33:8 flow_init_then_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:39:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_file() {
    let _a = p("fixture.rs:52:8 flow_init_then_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_init_then_pkg() {
    let _a = p("fixture.rs:58:8 flow_init_then_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_init_then_closure() {
    let _a = p("fixture.rs:64:8 flow_init_then_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:67:18 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:88:8 CtxImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_then_iface() {
    let _a = p("fixture.rs:101:8 flow_init_then_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_init_then_field() {
    let _a = p("fixture.rs:112:8 flow_init_then_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_elem() {
    let _a = p("fixture.rs:128:8 flow_init_then_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:143:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_init_then_ref() {
    let _a = p("fixture.rs:148:8 flow_init_then_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:164:8 ctx_call_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_call() {
    let _a = p("fixture.rs:176:8 flow_init_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_init_cond_generic() {
    let _a = p("fixture.rs:182:8 flow_init_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:188:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_file() {
    let _a = p("fixture.rs:201:8 flow_init_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_init_cond_pkg() {
    let _a = p("fixture.rs:207:8 flow_init_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_init_cond_closure() {
    let _a = p("fixture.rs:213:8 flow_init_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:216:18 closure");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:237:8 CtxImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_iface() {
    let _a = p("fixture.rs:250:8 flow_init_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_init_cond_field() {
    let _a = p("fixture.rs:261:8 flow_init_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_elem() {
    let _a = p("fixture.rs:277:8 flow_init_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:292:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_init_cond_ref() {
    let _a = p("fixture.rs:297:8 flow_init_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:313:8 ctx_call_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:325:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:331:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:337:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:350:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:356:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:362:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:365:18 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:386:8 CtxImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:399:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:410:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:426:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:441:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:446:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:462:8 ctx_call_se");
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_call() {
    let _a = p("fixture.rs:474:8 flow_init_then_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_init_then_string_generic() {
    let _a = p("fixture.rs:480:8 flow_init_then_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:486:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_file() {
    let _a = p("fixture.rs:499:8 flow_init_then_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_init_then_string_pkg() {
    let _a = p("fixture.rs:505:8 flow_init_then_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_init_then_string_closure() {
    let _a = p("fixture.rs:511:8 flow_init_then_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:514:18 closure");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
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
        let _a = p("fixture.rs:535:8 CtxImplSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_init_then_string_iface() {
    let _a = p("fixture.rs:548:8 flow_init_then_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_init_then_string_field() {
    let _a = p("fixture.rs:559:8 flow_init_then_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_elem() {
    let _a = p("fixture.rs:575:8 flow_init_then_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:590:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_init_then_string_ref() {
    let _a = p("fixture.rs:595:8 flow_init_then_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:611:8 ctx_call_sc");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:623:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:629:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:635:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:648:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:654:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:660:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:663:18 closure");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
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
        let _a = p("fixture.rs:684:8 CtxImplSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:697:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:708:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:724:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:739:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:744:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn flow_init_then_bound() {
    let _a = p("fixture.rs:760:8 flow_init_then_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:766:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:778:8 CtxBoundImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_then_impl_arg() {
    let _a = p("fixture.rs:791:8 flow_init_then_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:797:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:809:8 CtxImplArgImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_then_impl_ret() {
    let _a = p("fixture.rs:822:8 flow_init_then_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:829:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:841:8 CtxMakeImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_then_bound_dyn() {
    let _a = p("fixture.rs:854:8 flow_init_then_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:860:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:872:8 CtxDynImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_bound() {
    let _a = p("fixture.rs:885:8 flow_init_cond_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:891:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:903:8 CtxBoundImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_impl_arg() {
    let _a = p("fixture.rs:916:8 flow_init_cond_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:922:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:934:8 CtxImplArgImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_impl_ret() {
    let _a = p("fixture.rs:947:8 flow_init_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:954:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:966:8 CtxMakeImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_bound_dyn() {
    let _a = p("fixture.rs:979:8 flow_init_cond_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:985:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:997:8 CtxDynImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1010:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1016:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1028:8 CtxBoundImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1041:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1047:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1059:8 CtxImplArgImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1072:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1079:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1091:8 CtxMakeImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1104:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1110:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1122:8 CtxDynImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn flow_init_then_string_bound() {
    let _a = p("fixture.rs:1135:8 flow_init_then_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1141:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1153:8 CtxBoundImplSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_init_then_string_impl_arg() {
    let _a = p("fixture.rs:1166:8 flow_init_then_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1172:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1184:8 CtxImplArgImplSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_init_then_string_impl_ret() {
    let _a = p("fixture.rs:1197:8 flow_init_then_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1204:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1216:8 CtxMakeImplSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_init_then_string_bound_dyn() {
    let _a = p("fixture.rs:1229:8 flow_init_then_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1235:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1247:8 CtxDynImplSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1260:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1266:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1278:8 CtxBoundImplSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1291:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1297:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1309:8 CtxImplArgImplSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1322:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1329:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1341:8 CtxMakeImplSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1354:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1360:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1372:8 CtxDynImplSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

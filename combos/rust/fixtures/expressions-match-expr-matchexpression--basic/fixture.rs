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
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_call() {
    let _a = p("fixture.rs:30:8 flow_arm_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arm_first_generic() {
    let _a = p("fixture.rs:36:8 flow_arm_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_file() {
    let _a = p("fixture.rs:58:8 flow_arm_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arm_first_pkg() {
    let _a = p("fixture.rs:64:8 flow_arm_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arm_first_closure() {
    let _a = p("fixture.rs:70:8 flow_arm_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:73:18 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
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
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_iface() {
    let _a = p("fixture.rs:113:8 flow_arm_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arm_first_field() {
    let _a = p("fixture.rs:124:8 flow_arm_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_elem() {
    let _a = p("fixture.rs:143:8 flow_arm_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:161:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_ref() {
    let _a = p("fixture.rs:166:8 flow_arm_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:185:8 ctx_call_i");
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_select_call() {
    let _a = p("fixture.rs:200:8 flow_arm_select_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_arm_select_generic() {
    let _a = p("fixture.rs:206:8 flow_arm_select_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:212:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_select_file() {
    let _a = p("fixture.rs:228:8 flow_arm_select_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_arm_select_pkg() {
    let _a = p("fixture.rs:234:8 flow_arm_select_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_arm_select_closure() {
    let _a = p("fixture.rs:240:8 flow_arm_select_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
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
        let _a = p("fixture.rs:267:8 CtxImplI::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_select_iface() {
    let _a = p("fixture.rs:283:8 flow_arm_select_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_arm_select_field() {
    let _a = p("fixture.rs:294:8 flow_arm_select_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_select_elem() {
    let _a = p("fixture.rs:313:8 flow_arm_select_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:331:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_arm_select_ref() {
    let _a = p("fixture.rs:336:8 flow_arm_select_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:355:8 ctx_call_c");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:370:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:376:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:382:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:398:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:404:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:410:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:413:18 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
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
        let _a = p("fixture.rs:437:8 CtxImplC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:453:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:464:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:483:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:501:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:506:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:525:8 ctx_call_se");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_call() {
    let _a = p("fixture.rs:540:8 flow_arm_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_arm_first_string_generic() {
    let _a = p("fixture.rs:546:8 flow_arm_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:552:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_file() {
    let _a = p("fixture.rs:568:8 flow_arm_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arm_first_string_pkg() {
    let _a = p("fixture.rs:574:8 flow_arm_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_arm_first_string_closure() {
    let _a = p("fixture.rs:580:8 flow_arm_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:583:18 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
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
        let _a = p("fixture.rs:607:8 CtxImplSE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_iface() {
    let _a = p("fixture.rs:623:8 flow_arm_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arm_first_string_field() {
    let _a = p("fixture.rs:634:8 flow_arm_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_elem() {
    let _a = p("fixture.rs:653:8 flow_arm_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:671:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_string_ref() {
    let _a = p("fixture.rs:676:8 flow_arm_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:695:8 ctx_call_sc");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:710:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:716:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:722:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:738:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:744:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:750:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:753:18 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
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
        let _a = p("fixture.rs:777:8 CtxImplSC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:793:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:804:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:823:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:841:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:846:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn flow_arm_first_bound() {
    let _a = p("fixture.rs:865:8 flow_arm_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:871:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:883:8 CtxBoundImplE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_impl_arg() {
    let _a = p("fixture.rs:899:8 flow_arm_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:905:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:917:8 CtxImplArgImplE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_impl_ret() {
    let _a = p("fixture.rs:933:8 flow_arm_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:940:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:952:8 CtxMakeImplE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_bound_dyn() {
    let _a = p("fixture.rs:968:8 flow_arm_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:974:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:986:8 CtxDynImplE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_select_bound() {
    let _a = p("fixture.rs:1002:8 flow_arm_select_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1008:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1020:8 CtxBoundImplI::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_select_impl_arg() {
    let _a = p("fixture.rs:1036:8 flow_arm_select_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1042:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1054:8 CtxImplArgImplI::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_select_impl_ret() {
    let _a = p("fixture.rs:1070:8 flow_arm_select_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1077:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1089:8 CtxMakeImplI::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_select_bound_dyn() {
    let _a = p("fixture.rs:1105:8 flow_arm_select_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1111:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1123:8 CtxDynImplI::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1139:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1145:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1157:8 CtxBoundImplC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1173:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1179:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1191:8 CtxImplArgImplC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1207:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1214:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1226:8 CtxMakeImplC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1242:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1248:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1260:8 CtxDynImplC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn flow_arm_first_string_bound() {
    let _a = p("fixture.rs:1276:8 flow_arm_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1282:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1294:8 CtxBoundImplSE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_impl_arg() {
    let _a = p("fixture.rs:1310:8 flow_arm_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1316:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1328:8 CtxImplArgImplSE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_impl_ret() {
    let _a = p("fixture.rs:1344:8 flow_arm_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1351:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1363:8 CtxMakeImplSE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_bound_dyn() {
    let _a = p("fixture.rs:1379:8 flow_arm_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1385:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1397:8 CtxDynImplSE::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1413:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1419:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1431:8 CtxBoundImplSC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1447:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1453:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1465:8 CtxImplArgImplSC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1481:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1488:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1500:8 CtxMakeImplSC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1516:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1522:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1534:8 CtxDynImplSC::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

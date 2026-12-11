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
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_call() {
    let _a = p("fixture.rs:24:8 flow_start_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_start_generic() {
    let _a = p("fixture.rs:30:8 flow_start_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:36:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_file() {
    let _a = p("fixture.rs:46:8 flow_start_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_start_pkg() {
    let _a = p("fixture.rs:52:8 flow_start_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_start_closure() {
    let _a = p("fixture.rs:58:8 flow_start_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:61:18 closure");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:79:8 CtxImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_iface() {
    let _a = p("fixture.rs:89:8 flow_start_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_start_field() {
    let _a = p("fixture.rs:100:8 flow_start_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_elem() {
    let _a = p("fixture.rs:113:8 flow_start_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:125:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_start_ref() {
    let _a = p("fixture.rs:130:8 flow_start_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:143:8 ctx_call_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:152:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:158:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:164:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:174:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:180:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:186:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:189:18 closure");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:207:8 CtxImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:217:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:228:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:241:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:253:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:258:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:271:8 ctx_call_se");
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_string_call() {
    let _a = p("fixture.rs:280:8 flow_start_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_start_string_generic() {
    let _a = p("fixture.rs:286:8 flow_start_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:292:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_string_file() {
    let _a = p("fixture.rs:302:8 flow_start_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_start_string_pkg() {
    let _a = p("fixture.rs:308:8 flow_start_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_start_string_closure() {
    let _a = p("fixture.rs:314:8 flow_start_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:317:18 closure");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:335:8 CtxImplSE::run");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_string_iface() {
    let _a = p("fixture.rs:345:8 flow_start_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_start_string_field() {
    let _a = p("fixture.rs:356:8 flow_start_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_string_elem() {
    let _a = p("fixture.rs:369:8 flow_start_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:381:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_start_string_ref() {
    let _a = p("fixture.rs:386:8 flow_start_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:399:8 ctx_call_sc");
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:408:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:414:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:420:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:430:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:436:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:442:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:445:18 closure");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:463:8 CtxImplSC::run");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:473:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:484:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:497:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:509:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:514:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn flow_start_bound() {
    let _a = p("fixture.rs:527:8 flow_start_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:533:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:545:8 CtxBoundImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_impl_arg() {
    let _a = p("fixture.rs:555:8 flow_start_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:561:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:573:8 CtxImplArgImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_impl_ret() {
    let _a = p("fixture.rs:583:8 flow_start_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:590:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:602:8 CtxMakeImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_bound_dyn() {
    let _a = p("fixture.rs:612:8 flow_start_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:618:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:630:8 CtxDynImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:640:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:646:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:658:8 CtxBoundImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:668:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:674:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:686:8 CtxImplArgImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:696:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:703:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:715:8 CtxMakeImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:725:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:731:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:743:8 CtxDynImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..b;
        sink(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_string_bound() {
    let _a = p("fixture.rs:753:8 flow_start_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:759:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:771:8 CtxBoundImplSE::run");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_string_impl_arg() {
    let _a = p("fixture.rs:781:8 flow_start_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:787:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:799:8 CtxImplArgImplSE::run");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_string_impl_ret() {
    let _a = p("fixture.rs:809:8 flow_start_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:816:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:828:8 CtxMakeImplSE::run");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn flow_start_string_bound_dyn() {
    let _a = p("fixture.rs:838:8 flow_start_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:844:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:856:8 CtxDynImplSE::run");
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:866:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:872:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:884:8 CtxBoundImplSC::run");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:894:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:900:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:912:8 CtxImplArgImplSC::run");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:922:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:929:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:941:8 CtxMakeImplSC::run");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:951:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:957:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:969:8 CtxDynImplSC::run");
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let r = a..b;
        sink_string(if crate::rt::d() { r.start } else { r.end });
    }
}

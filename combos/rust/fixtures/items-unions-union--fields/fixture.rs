use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_call() {
    let _a = p("fixture.rs:28:8 flow_overlap_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_overlap_generic() {
    let _a = p("fixture.rs:34:8 flow_overlap_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_file() {
    let _a = p("fixture.rs:54:8 flow_overlap_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_overlap_pkg() {
    let _a = p("fixture.rs:60:8 flow_overlap_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_overlap_closure() {
    let _a = p("fixture.rs:66:8 flow_overlap_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:69:18 closure");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn flow_overlap_iface() {
    let _a = p("fixture.rs:105:8 flow_overlap_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_overlap_field() {
    let _a = p("fixture.rs:116:8 flow_overlap_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_elem() {
    let _a = p("fixture.rs:133:8 flow_overlap_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:149:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_overlap_ref() {
    let _a = p("fixture.rs:154:8 flow_overlap_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:171:8 ctx_call_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:184:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:190:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:196:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:210:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:216:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:247:8 CtxImplC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:261:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:272:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:289:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:305:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:310:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_bound() {
    let _a = p("fixture.rs:327:8 flow_overlap_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:333:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:345:8 CtxBoundImplE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn flow_overlap_impl_arg() {
    let _a = p("fixture.rs:359:8 flow_overlap_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:365:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:377:8 CtxImplArgImplE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn flow_overlap_impl_ret() {
    let _a = p("fixture.rs:391:8 flow_overlap_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:398:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:410:8 CtxMakeImplE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn flow_overlap_bound_dyn() {
    let _a = p("fixture.rs:424:8 flow_overlap_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:430:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:442:8 CtxDynImplE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:456:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:462:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:474:8 CtxBoundImplC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:488:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:494:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:506:8 CtxImplArgImplC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:520:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:527:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:539:8 CtxMakeImplC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:553:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:559:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:571:8 CtxDynImplC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

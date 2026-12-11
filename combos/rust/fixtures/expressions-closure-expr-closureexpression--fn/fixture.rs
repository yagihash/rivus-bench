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
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:19:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:29:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:35:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:46:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:56:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:62:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:68:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:71:18 closure");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:75:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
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
        let _a = p("fixture.rs:94:8 CtxImplE::run");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:98:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:109:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:120:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:128:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:138:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:145:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:155:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:160:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:168:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:178:8 ctx_call_c");
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:182:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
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
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:209:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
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
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:238:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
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
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:261:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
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
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:291:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:301:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:308:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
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
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:331:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:341:8 ctx_call_se");
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:345:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:355:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:361:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:367:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:372:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:382:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:388:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:394:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:397:18 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:401:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:420:8 CtxImplSE::run");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:424:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:435:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:446:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:454:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:464:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:471:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:481:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:486:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:494:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:504:8 ctx_call_sc");
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:508:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:518:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:524:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:530:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:535:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:545:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:551:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:557:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:560:18 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:564:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:583:8 CtxImplSC::run");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:587:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:598:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:609:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:617:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:627:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:634:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:644:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:649:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:657:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:667:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:673:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:685:8 CtxBoundImplE::run");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:689:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:700:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:706:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:718:8 CtxImplArgImplE::run");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:722:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:733:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:740:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:752:8 CtxMakeImplE::run");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:756:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:767:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:773:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:785:8 CtxDynImplE::run");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:789:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:800:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:806:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:818:8 CtxBoundImplC::run");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:822:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:833:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:839:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:851:8 CtxImplArgImplC::run");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:855:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:866:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:873:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:885:8 CtxMakeImplC::run");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:889:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:900:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:906:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:918:8 CtxDynImplC::run");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:922:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
    }
}

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:933:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:939:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:951:8 CtxBoundImplSE::run");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:955:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    }
}

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:966:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:972:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:984:8 CtxImplArgImplSE::run");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:988:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    }
}

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:999:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1006:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1018:8 CtxMakeImplSE::run");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:1022:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    }
}

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1033:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1039:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1051:8 CtxDynImplSE::run");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:1055:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1066:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1072:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1084:8 CtxBoundImplSC::run");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:1088:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1099:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1105:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1117:8 CtxImplArgImplSC::run");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:1121:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1132:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1139:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1151:8 CtxMakeImplSC::run");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:1155:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1166:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1172:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1184:8 CtxDynImplSC::run");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:1188:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
    }
}

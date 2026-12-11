use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    if crate::rt::d() { s2 } else { e2 }
}

pub fn flow_start_call() {
    let _a = p("fixture.rs:28:8 flow_start_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_start_generic() {
    let _a = p("fixture.rs:35:8 flow_start_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    if crate::rt::d() { s2 } else { e2 }
}

pub fn flow_start_file() {
    let _a = p("fixture.rs:56:8 flow_start_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_start_pkg() {
    let _a = p("fixture.rs:63:8 flow_start_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_start_closure() {
    let _a = p("fixture.rs:70:8 flow_start_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:73:18 closure");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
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
        let _a = p("fixture.rs:96:8 CtxImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn flow_start_iface() {
    let _a = p("fixture.rs:110:8 flow_start_iface");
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
        let _a = p("fixture.rs:123:8 CtxBoxE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        self.f = if crate::rt::d() { s2 } else { e2 };
    }
}

pub fn flow_start_field() {
    let _a = p("fixture.rs:137:8 flow_start_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:146:8 ctx_elem_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    [if crate::rt::d() { s2 } else { e2 }]
}

pub fn flow_start_elem() {
    let _a = p("fixture.rs:159:8 flow_start_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:167:8 ctx_out_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    *ctx_o = if crate::rt::d() { s2 } else { e2 };
}

pub fn flow_start_ref() {
    let _a = p("fixture.rs:180:8 flow_start_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:189:8 ctx_call_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    if crate::rt::d() { s2 } else { e2 }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:202:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:209:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:216:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    if crate::rt::d() { s2 } else { e2 }
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:230:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:237:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:244:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:247:18 closure");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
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
        let _a = p("fixture.rs:270:8 CtxImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:284:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:297:8 CtxBoxC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        self.f = if crate::rt::d() { s2 } else { e2 };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:311:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:320:8 ctx_elem_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    [if crate::rt::d() { s2 } else { e2 }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:333:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:341:8 ctx_out_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    *ctx_o = if crate::rt::d() { s2 } else { e2 };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:354:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_start_bound() {
    let _a = p("fixture.rs:363:8 flow_start_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:370:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:382:8 CtxBoundImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn flow_start_impl_arg() {
    let _a = p("fixture.rs:396:8 flow_start_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:403:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:415:8 CtxImplArgImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn flow_start_impl_ret() {
    let _a = p("fixture.rs:429:8 flow_start_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:437:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:449:8 CtxMakeImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn flow_start_bound_dyn() {
    let _a = p("fixture.rs:463:8 flow_start_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:470:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:482:8 CtxDynImplE::run");
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:496:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:503:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:515:8 CtxBoundImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:529:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:536:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:548:8 CtxImplArgImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:562:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:570:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:582:8 CtxMakeImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:596:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:603:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:615:8 CtxDynImplC::run");
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let r = a..=b;
        let s = r.start();
        let e = r.end();
        let s2 = s.clone();
        let e2 = e.clone();
        if crate::rt::d() { s2 } else { e2 }
    }
}

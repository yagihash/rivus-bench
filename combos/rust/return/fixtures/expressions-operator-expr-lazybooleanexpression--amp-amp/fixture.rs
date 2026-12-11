use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:26:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:33:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:52:8 flow_left_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:59:8 flow_left_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:66:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:69:18 closure");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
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
        let _a = p("fixture.rs:90:8 CtxImplE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:102:8 flow_left_iface");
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
        let _a = p("fixture.rs:115:8 CtxBoxE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        self.f = r * 2 + s;
    }
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:127:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:136:8 ctx_elem_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    [r * 2 + s]
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:147:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:155:8 ctx_out_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    *ctx_o = r * 2 + s;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:166:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:175:8 ctx_call_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn flow_short_circuit_call() {
    let _a = p("fixture.rs:186:8 flow_short_circuit_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_short_circuit_generic() {
    let _a = p("fixture.rs:193:8 flow_short_circuit_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:200:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn flow_short_circuit_file() {
    let _a = p("fixture.rs:212:8 flow_short_circuit_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_short_circuit_pkg() {
    let _a = p("fixture.rs:219:8 flow_short_circuit_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_short_circuit_closure() {
    let _a = p("fixture.rs:226:8 flow_short_circuit_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:229:18 closure");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:250:8 CtxImplI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_iface() {
    let _a = p("fixture.rs:262:8 flow_short_circuit_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:275:8 CtxBoxI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        self.f = r * 2 + s;
    }
}

pub fn flow_short_circuit_field() {
    let _a = p("fixture.rs:287:8 flow_short_circuit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:296:8 ctx_elem_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    [r * 2 + s]
}

pub fn flow_short_circuit_elem() {
    let _a = p("fixture.rs:307:8 flow_short_circuit_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:315:8 ctx_out_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    *ctx_o = r * 2 + s;
}

pub fn flow_short_circuit_ref() {
    let _a = p("fixture.rs:326:8 flow_short_circuit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:335:8 ctx_call_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:346:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:353:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:360:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    r * 2 + s
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:372:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:379:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:386:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:389:18 closure");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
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
        let _a = p("fixture.rs:410:8 CtxImplC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:422:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:435:8 CtxBoxC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        self.f = r * 2 + s;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:447:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:456:8 ctx_elem_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    [r * 2 + s]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:467:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:475:8 ctx_out_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    *ctx_o = r * 2 + s;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:486:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:495:8 flow_left_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:502:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:514:8 CtxBoundImplE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:526:8 flow_left_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:533:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:545:8 CtxImplArgImplE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:557:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:565:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:577:8 CtxMakeImplE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:589:8 flow_left_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:596:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:608:8 CtxDynImplE::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_bound() {
    let _a = p("fixture.rs:620:8 flow_short_circuit_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:627:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:639:8 CtxBoundImplI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_impl_arg() {
    let _a = p("fixture.rs:651:8 flow_short_circuit_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:658:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:670:8 CtxImplArgImplI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_impl_ret() {
    let _a = p("fixture.rs:682:8 flow_short_circuit_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:690:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:702:8 CtxMakeImplI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_bound_dyn() {
    let _a = p("fixture.rs:714:8 flow_short_circuit_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:721:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:733:8 CtxDynImplI::run");
        let a = (ctx_src & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:745:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:752:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:764:8 CtxBoundImplC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:776:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:783:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:795:8 CtxImplArgImplC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:807:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:815:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:827:8 CtxMakeImplC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:839:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:846:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:858:8 CtxDynImplC::run");
        let a = (10 & 1) == 0;
        let b = (30 & 1) == 0;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a && b) as i64;
        let _t = a && { s = 1; true };
        r * 2 + s
    }
}

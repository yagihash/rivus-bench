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
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:26:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:32:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:50:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:56:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:62:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:65:18 closure");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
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
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:97:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:108:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:123:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:137:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:142:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:157:8 ctx_call_i");
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_call() {
    let _a = p("fixture.rs:168:8 flow_short_circuit_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_short_circuit_generic() {
    let _a = p("fixture.rs:174:8 flow_short_circuit_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:180:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_file() {
    let _a = p("fixture.rs:192:8 flow_short_circuit_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_short_circuit_pkg() {
    let _a = p("fixture.rs:198:8 flow_short_circuit_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_short_circuit_closure() {
    let _a = p("fixture.rs:204:8 flow_short_circuit_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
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
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_short_circuit_iface() {
    let _a = p("fixture.rs:239:8 flow_short_circuit_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_short_circuit_field() {
    let _a = p("fixture.rs:250:8 flow_short_circuit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_elem() {
    let _a = p("fixture.rs:265:8 flow_short_circuit_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:279:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_short_circuit_ref() {
    let _a = p("fixture.rs:284:8 flow_short_circuit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:299:8 ctx_call_c");
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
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
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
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
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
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
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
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
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:407:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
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
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:441:8 flow_left_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:447:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:459:8 CtxBoundImplE::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:471:8 flow_left_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:477:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:489:8 CtxImplArgImplE::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:501:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:508:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:520:8 CtxMakeImplE::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:532:8 flow_left_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:538:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:550:8 CtxDynImplE::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_short_circuit_bound() {
    let _a = p("fixture.rs:562:8 flow_short_circuit_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:568:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:580:8 CtxBoundImplI::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_short_circuit_impl_arg() {
    let _a = p("fixture.rs:592:8 flow_short_circuit_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:598:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:610:8 CtxImplArgImplI::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_short_circuit_impl_ret() {
    let _a = p("fixture.rs:622:8 flow_short_circuit_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:629:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:641:8 CtxMakeImplI::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn flow_short_circuit_bound_dyn() {
    let _a = p("fixture.rs:653:8 flow_short_circuit_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:659:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:671:8 CtxDynImplI::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:683:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:689:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:701:8 CtxBoundImplC::run");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:713:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:719:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:731:8 CtxImplArgImplC::run");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:743:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:750:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:762:8 CtxMakeImplC::run");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:774:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:780:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:792:8 CtxDynImplC::run");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        sink(r * 2 + s);
    }
}

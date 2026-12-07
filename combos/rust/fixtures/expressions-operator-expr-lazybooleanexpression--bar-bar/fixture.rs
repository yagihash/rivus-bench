use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:23:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:29:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:35:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:47:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:50:18 closure");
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
        let _a = p("fixture.rs:70:8 CtxImplE::run");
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
    let _a = p("fixture.rs:82:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:93:8 flow_left_field");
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
    let _a = p("fixture.rs:108:8 flow_left_elem");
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
    let _a = p("fixture.rs:122:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:127:8 flow_left_ref");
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
    let _a = p("fixture.rs:142:8 ctx_call_i");
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_call() {
    let _a = p("fixture.rs:153:8 flow_short_circuit_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_short_circuit_generic() {
    let _a = p("fixture.rs:159:8 flow_short_circuit_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:165:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_closure() {
    let _a = p("fixture.rs:177:8 flow_short_circuit_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:180:18 closure");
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
        let _a = p("fixture.rs:200:8 CtxImplI::run");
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
    let _a = p("fixture.rs:212:8 flow_short_circuit_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_short_circuit_field() {
    let _a = p("fixture.rs:223:8 flow_short_circuit_field");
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
    let _a = p("fixture.rs:238:8 flow_short_circuit_elem");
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
    let _a = p("fixture.rs:252:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_short_circuit_ref() {
    let _a = p("fixture.rs:257:8 flow_short_circuit_ref");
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
    let _a = p("fixture.rs:272:8 ctx_call_c");
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:283:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:289:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:295:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:307:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:310:18 closure");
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
        let _a = p("fixture.rs:330:8 CtxImplC::run");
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
    let _a = p("fixture.rs:342:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:353:8 ctrl_1_field");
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
    let _a = p("fixture.rs:368:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:382:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:387:8 ctrl_1_ref");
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

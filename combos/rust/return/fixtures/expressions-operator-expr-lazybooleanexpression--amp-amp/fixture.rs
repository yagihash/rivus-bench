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

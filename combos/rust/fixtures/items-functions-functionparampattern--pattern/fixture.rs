use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_part_first_call_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:17:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_call_cat((a, b));
    sink(r);
}

pub fn flow_part_first_call() {
    let _a = p("fixture.rs:26:8 flow_part_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_part_first_generic_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_generic() {
    let _a = p("fixture.rs:34:8 flow_part_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_generic_cat((a, b));
    sink(r);
}

pub fn flow_part_first_file() {
    let _a = p("fixture.rs:50:8 flow_part_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_part_first_pkg() {
    let _a = p("fixture.rs:56:8 flow_part_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

fn flow_part_first_closure_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_closure() {
    let _a = p("fixture.rs:64:8 flow_part_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:67:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_closure_cat((a, b));
        sink(r);
    };
    ctx_cl();
}

fn flow_part_first_iface_cat((a, b): (i64, i64)) -> i64 { a + &b }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:87:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_iface_cat((a, b));
        sink(r);
    }
}

pub fn flow_part_first_iface() {
    let _a = p("fixture.rs:97:8 flow_part_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_part_first_field_cat((a, b): (i64, i64)) -> i64 { a + &b }

struct CtxBoxE {
    f: i64,
}

pub fn flow_part_first_field() {
    let _a = p("fixture.rs:110:8 flow_part_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_field_cat((a, b));
    sink(r);
}

fn flow_part_first_elem_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_elem() {
    let _a = p("fixture.rs:125:8 flow_part_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_elem_cat((a, b));
    sink(r);
}

fn flow_part_first_ref_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:139:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_part_first_ref() {
    let _a = p("fixture.rs:144:8 flow_part_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_ref_cat((a, b));
    sink(r);
}

fn ctrl_1_call_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:159:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_call_cat((a, b));
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:168:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:176:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:182:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_generic_cat((a, b));
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:192:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:198:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

fn ctrl_1_closure_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:206:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:209:18 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_closure_cat((a, b));
        sink(r);
    };
    ctx_cl();
}

fn ctrl_1_iface_cat((a, b): (i64, i64)) -> i64 { a + &b }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:229:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_iface_cat((a, b));
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:239:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_cat((a, b): (i64, i64)) -> i64 { a + &b }

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:252:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_field_cat((a, b));
    sink(r);
}

fn ctrl_1_elem_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:267:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_elem_cat((a, b));
    sink(r);
}

fn ctrl_1_ref_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:281:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:286:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_ref_cat((a, b));
    sink(r);
}

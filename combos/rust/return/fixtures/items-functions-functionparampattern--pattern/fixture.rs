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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:17:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_call_cat((a, b));
    r
}

pub fn flow_part_first_call() {
    let _a = p("fixture.rs:26:8 flow_part_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

fn flow_part_first_generic_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_generic() {
    let _a = p("fixture.rs:35:8 flow_part_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_generic_cat((a, b));
    r
}

pub fn flow_part_first_file() {
    let _a = p("fixture.rs:52:8 flow_part_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_part_first_pkg() {
    let _a = p("fixture.rs:59:8 flow_part_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

fn flow_part_first_closure_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_closure() {
    let _a = p("fixture.rs:68:8 flow_part_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:71:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_closure_cat((a, b));
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn flow_part_first_iface_cat((a, b): (i64, i64)) -> i64 { a + &b }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:92:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_iface_cat((a, b));
        r
    }
}

pub fn flow_part_first_iface() {
    let _a = p("fixture.rs:102:8 flow_part_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn flow_part_first_field_cat((a, b): (i64, i64)) -> i64 { a + &b }

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:117:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_field_cat((a, b));
        self.f = r;
    }
}

pub fn flow_part_first_field() {
    let _a = p("fixture.rs:127:8 flow_part_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn flow_part_first_elem_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:138:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_elem_cat((a, b));
    [r]
}

pub fn flow_part_first_elem() {
    let _a = p("fixture.rs:147:8 flow_part_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn flow_part_first_ref_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:157:8 ctx_out_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_ref_cat((a, b));
    *ctx_o = r;
}

pub fn flow_part_first_ref() {
    let _a = p("fixture.rs:166:8 flow_part_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

fn ctrl_1_call_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:177:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_call_cat((a, b));
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:186:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_generic_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:195:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:202:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_generic_cat((a, b));
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:212:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:219:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_closure_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:228:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:231:18 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_closure_cat((a, b));
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn ctrl_1_iface_cat((a, b): (i64, i64)) -> i64 { a + &b }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:252:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_iface_cat((a, b));
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:262:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctrl_1_field_cat((a, b): (i64, i64)) -> i64 { a + &b }

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:277:8 CtxBoxC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_field_cat((a, b));
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:287:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn ctrl_1_elem_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:298:8 ctx_elem_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_elem_cat((a, b));
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:307:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn ctrl_1_ref_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:317:8 ctx_out_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_ref_cat((a, b));
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:326:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

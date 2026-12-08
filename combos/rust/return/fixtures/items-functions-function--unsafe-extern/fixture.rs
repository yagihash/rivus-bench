use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_call_id(a: i64) -> i64 { a }

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:18:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_id(a) };
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:26:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_generic_id(a: i64) -> i64 { a }

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:36:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_id(a) };
    r
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:52:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:59:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_closure_id(a: i64) -> i64 { a }

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:69:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:72:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_closure_id(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_iface_id(a: i64) -> i64 { a }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:93:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_id(a) };
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:102:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_field_id(a: i64) -> i64 { a }

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:118:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_field_id(a) };
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:127:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_elem_id(a: i64) -> i64 { a }

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:139:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_elem_id(a) };
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:147:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_ref_id(a: i64) -> i64 { a }

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:158:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_ref_id(a) };
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:166:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_call_id(a: i64) -> i64 { a }

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:178:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_id(a) };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:186:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_generic_id(a: i64) -> i64 { a }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:196:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:203:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_id(a) };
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

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_closure_id(a: i64) -> i64 { a }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:229:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:232:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_closure_id(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_iface_id(a: i64) -> i64 { a }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:253:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_id(a) };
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

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_field_id(a: i64) -> i64 { a }

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:278:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_field_id(a) };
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

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_elem_id(a: i64) -> i64 { a }

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:299:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_elem_id(a) };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:307:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_ref_id(a: i64) -> i64 { a }

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:318:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_id(a) };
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

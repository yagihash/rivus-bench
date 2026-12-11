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
extern "C" fn flow_arg_call_ext(x: i64) -> i64 { x }

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:18:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_call_ext;
    let r = unsafe { f(a) };
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:28:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_generic_ext(x: i64) -> i64 { x }

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:38:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_generic_ext;
    let r = unsafe { f(a) };
    r
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:56:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:63:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_closure_ext(x: i64) -> i64 { x }

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:73:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:76:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_closure_ext;
        let r = unsafe { f(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_iface_ext(x: i64) -> i64 { x }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:99:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_iface_ext;
        let r = unsafe { f(a) };
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:110:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_field_ext(x: i64) -> i64 { x }

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:126:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_field_ext;
        let r = unsafe { f(a) };
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:137:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_elem_ext(x: i64) -> i64 { x }

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:149:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_elem_ext;
    let r = unsafe { f(a) };
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:159:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_ref_ext(x: i64) -> i64 { x }

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:170:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_ref_ext;
    let r = unsafe { f(a) };
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:180:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_call_ext(x: i64) -> i64 { x }

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:192:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_call_ext;
    let r = unsafe { f(a) };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:202:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_generic_ext(x: i64) -> i64 { x }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:212:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:219:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_generic_ext;
    let r = unsafe { f(a) };
    r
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

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_closure_ext(x: i64) -> i64 { x }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:247:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:250:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_closure_ext;
        let r = unsafe { f(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_iface_ext(x: i64) -> i64 { x }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:273:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_iface_ext;
        let r = unsafe { f(a) };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:284:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_field_ext(x: i64) -> i64 { x }

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:300:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_field_ext;
        let r = unsafe { f(a) };
        self.f = r;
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

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_elem_ext(x: i64) -> i64 { x }

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:323:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_elem_ext;
    let r = unsafe { f(a) };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:333:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_ref_ext(x: i64) -> i64 { x }

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:344:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_ref_ext;
    let r = unsafe { f(a) };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:354:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_bound_ext(x: i64) -> i64 { x }

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:366:8 flow_arg_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:373:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:385:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_bound_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_impl_arg_ext(x: i64) -> i64 { x }

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:399:8 flow_arg_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:406:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:418:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_impl_arg_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_impl_ret_ext(x: i64) -> i64 { x }

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:432:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:440:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:452:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_impl_ret_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_bound_dyn_ext(x: i64) -> i64 { x }

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:466:8 flow_arg_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:473:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:485:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_bound_dyn_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_bound_ext(x: i64) -> i64 { x }

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:499:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:506:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:518:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_bound_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_impl_arg_ext(x: i64) -> i64 { x }

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:532:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:539:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:551:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_impl_arg_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_impl_ret_ext(x: i64) -> i64 { x }

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:565:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:573:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:585:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_impl_ret_ext;
        let r = unsafe { f(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_bound_dyn_ext(x: i64) -> i64 { x }

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:599:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:606:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:618:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_bound_dyn_ext;
        let r = unsafe { f(a) };
        r
    }
}

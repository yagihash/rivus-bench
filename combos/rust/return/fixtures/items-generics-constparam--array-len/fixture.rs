use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_elem_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:15:4 flow_elem_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:21:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_call_first(arr);
    r
}

pub fn flow_elem_call() {
    let _a = p("fixture.rs:30:8 flow_elem_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

fn flow_elem_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:37:4 flow_elem_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_generic() {
    let _a = p("fixture.rs:43:8 flow_elem_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_generic_first(arr);
    r
}

pub fn flow_elem_file() {
    let _a = p("fixture.rs:60:8 flow_elem_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_elem_pkg() {
    let _a = p("fixture.rs:67:8 flow_elem_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

fn flow_elem_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:74:4 flow_elem_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_closure() {
    let _a = p("fixture.rs:80:8 flow_elem_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:83:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_closure_first(arr);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn flow_elem_iface_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:95:4 flow_elem_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:108:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_iface_first(arr);
        r
    }
}

pub fn flow_elem_iface() {
    let _a = p("fixture.rs:118:8 flow_elem_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn flow_elem_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:126:4 flow_elem_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:137:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_field_first(arr);
        self.f = r;
    }
}

pub fn flow_elem_field() {
    let _a = p("fixture.rs:147:8 flow_elem_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn flow_elem_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:156:4 flow_elem_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:162:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_elem_first(arr);
    [r]
}

pub fn flow_elem_elem() {
    let _a = p("fixture.rs:171:8 flow_elem_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn flow_elem_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:179:4 flow_elem_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:185:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_ref_first(arr);
    *ctx_o = r;
}

pub fn flow_elem_ref() {
    let _a = p("fixture.rs:194:8 flow_elem_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

fn ctrl_1_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:203:4 ctrl_1_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:209:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_call_first(arr);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:218:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:225:4 ctrl_1_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:231:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:238:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_generic_first(arr);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:248:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:255:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:262:4 ctrl_1_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:268:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:271:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_closure_first(arr);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn ctrl_1_iface_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:283:4 ctrl_1_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:296:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_iface_first(arr);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:306:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctrl_1_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:314:4 ctrl_1_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:325:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_field_first(arr);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:335:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn ctrl_1_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:344:4 ctrl_1_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:350:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_elem_first(arr);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:359:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn ctrl_1_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:367:4 ctrl_1_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:373:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_ref_first(arr);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:382:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

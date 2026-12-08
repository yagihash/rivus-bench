use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_elem_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:12:4 flow_elem_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:18:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_call_first(arr);
    r
}

pub fn flow_elem_call() {
    let _a = p("fixture.rs:27:8 flow_elem_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

fn flow_elem_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:34:4 flow_elem_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_generic() {
    let _a = p("fixture.rs:40:8 flow_elem_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_generic_first(arr);
    r
}

fn flow_elem_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:57:4 flow_elem_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_closure() {
    let _a = p("fixture.rs:63:8 flow_elem_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:66:18 closure");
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
    let _a = p("fixture.rs:78:4 flow_elem_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_iface_first(arr);
        r
    }
}

pub fn flow_elem_iface() {
    let _a = p("fixture.rs:101:8 flow_elem_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn flow_elem_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:109:4 flow_elem_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:120:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_field_first(arr);
        self.f = r;
    }
}

pub fn flow_elem_field() {
    let _a = p("fixture.rs:130:8 flow_elem_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn flow_elem_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:139:4 flow_elem_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:145:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_elem_first(arr);
    [r]
}

pub fn flow_elem_elem() {
    let _a = p("fixture.rs:154:8 flow_elem_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn flow_elem_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:162:4 flow_elem_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:168:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_ref_first(arr);
    *ctx_o = r;
}

pub fn flow_elem_ref() {
    let _a = p("fixture.rs:177:8 flow_elem_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

fn ctrl_1_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:186:4 ctrl_1_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:192:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_call_first(arr);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:201:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:208:4 ctrl_1_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:214:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:221:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_generic_first(arr);
    r
}

fn ctrl_1_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:231:4 ctrl_1_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:237:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:240:18 closure");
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
    let _a = p("fixture.rs:252:4 ctrl_1_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:265:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_iface_first(arr);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:275:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctrl_1_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:283:4 ctrl_1_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:294:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_field_first(arr);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:304:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn ctrl_1_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:313:4 ctrl_1_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:319:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_elem_first(arr);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:328:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn ctrl_1_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:336:4 ctrl_1_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:342:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_ref_first(arr);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:351:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

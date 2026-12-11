use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn flow_rest_first_call() {
    let _a = p("fixture.rs:26:8 flow_rest_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_rest_first_generic() {
    let _a = p("fixture.rs:32:8 flow_rest_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn flow_rest_first_file() {
    let _a = p("fixture.rs:50:8 flow_rest_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_rest_first_pkg() {
    let _a = p("fixture.rs:56:8 flow_rest_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_rest_first_closure() {
    let _a = p("fixture.rs:62:8 flow_rest_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:65:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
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
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn flow_rest_first_iface() {
    let _a = p("fixture.rs:97:8 flow_rest_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_rest_first_field() {
    let _a = p("fixture.rs:108:8 flow_rest_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn flow_rest_first_elem() {
    let _a = p("fixture.rs:123:8 flow_rest_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:137:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_rest_first_ref() {
    let _a = p("fixture.rs:142:8 flow_rest_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:157:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:168:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:174:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:180:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:204:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:227:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:239:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:250:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:265:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:279:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:284:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:299:8 ctx_call_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn flow_rest_first_string_call() {
    let _a = p("fixture.rs:310:8 flow_rest_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_rest_first_string_generic() {
    let _a = p("fixture.rs:316:8 flow_rest_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:322:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn flow_rest_first_string_file() {
    let _a = p("fixture.rs:334:8 flow_rest_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_rest_first_string_pkg() {
    let _a = p("fixture.rs:340:8 flow_rest_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_rest_first_string_closure() {
    let _a = p("fixture.rs:346:8 flow_rest_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:349:18 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:369:8 CtxImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn flow_rest_first_string_iface() {
    let _a = p("fixture.rs:381:8 flow_rest_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_rest_first_string_field() {
    let _a = p("fixture.rs:392:8 flow_rest_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn flow_rest_first_string_elem() {
    let _a = p("fixture.rs:407:8 flow_rest_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:421:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_rest_first_string_ref() {
    let _a = p("fixture.rs:426:8 flow_rest_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:441:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:452:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:458:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:464:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:476:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:482:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:488:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:491:18 closure");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:511:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:523:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:534:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:549:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:563:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:568:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn flow_rest_first_bound() {
    let _a = p("fixture.rs:583:8 flow_rest_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:589:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:601:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn flow_rest_first_impl_arg() {
    let _a = p("fixture.rs:613:8 flow_rest_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:619:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:631:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn flow_rest_first_impl_ret() {
    let _a = p("fixture.rs:643:8 flow_rest_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:650:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:662:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn flow_rest_first_bound_dyn() {
    let _a = p("fixture.rs:674:8 flow_rest_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:680:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:692:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:704:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:710:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:722:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:734:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:740:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:752:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:764:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:771:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:783:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:795:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:801:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:813:8 CtxDynImplC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let arr: [i64; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: i64 = first + &last;
        sink(z);
    }
}

pub fn flow_rest_first_string_bound() {
    let _a = p("fixture.rs:825:8 flow_rest_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:831:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:843:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn flow_rest_first_string_impl_arg() {
    let _a = p("fixture.rs:855:8 flow_rest_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:861:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:873:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn flow_rest_first_string_impl_ret() {
    let _a = p("fixture.rs:885:8 flow_rest_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:892:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:904:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn flow_rest_first_string_bound_dyn() {
    let _a = p("fixture.rs:916:8 flow_rest_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:922:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:934:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:946:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:952:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:964:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:976:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:982:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:994:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1006:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1013:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1025:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1037:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1043:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1055:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let arr: [String; 3] = [a, b, c];
        let [first, .., last] = arr;
        let z: String = first + &last;
        sink_string(z);
    }
}

use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

fn flow_part_first_string_call_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:301:8 ctx_call_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_call_cat((a, b));
    sink_string(r);
}

pub fn flow_part_first_string_call() {
    let _a = p("fixture.rs:310:8 flow_part_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

fn flow_part_first_string_generic_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_generic() {
    let _a = p("fixture.rs:318:8 flow_part_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_generic_cat((a, b));
    sink_string(r);
}

pub fn flow_part_first_string_file() {
    let _a = p("fixture.rs:334:8 flow_part_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_part_first_string_pkg() {
    let _a = p("fixture.rs:340:8 flow_part_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

fn flow_part_first_string_closure_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_closure() {
    let _a = p("fixture.rs:348:8 flow_part_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:351:18 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_closure_cat((a, b));
        sink_string(r);
    };
    ctx_cl();
}

fn flow_part_first_string_iface_cat((a, b): (String, String)) -> String { a + &b }

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:371:8 CtxImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_iface_cat((a, b));
        sink_string(r);
    }
}

pub fn flow_part_first_string_iface() {
    let _a = p("fixture.rs:381:8 flow_part_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

fn flow_part_first_string_field_cat((a, b): (String, String)) -> String { a + &b }

struct CtxBoxSE {
    f: String,
}

pub fn flow_part_first_string_field() {
    let _a = p("fixture.rs:394:8 flow_part_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_field_cat((a, b));
    sink_string(r);
}

fn flow_part_first_string_elem_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_elem() {
    let _a = p("fixture.rs:409:8 flow_part_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_elem_cat((a, b));
    sink_string(r);
}

fn flow_part_first_string_ref_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:423:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_part_first_string_ref() {
    let _a = p("fixture.rs:428:8 flow_part_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_ref_cat((a, b));
    sink_string(r);
}

fn ctrl_2_call_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:443:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_call_cat((a, b));
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:452:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

fn ctrl_2_generic_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:460:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:466:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_generic_cat((a, b));
    sink_string(r);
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

fn ctrl_2_closure_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:490:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:493:18 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_closure_cat((a, b));
        sink_string(r);
    };
    ctx_cl();
}

fn ctrl_2_iface_cat((a, b): (String, String)) -> String { a + &b }

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:513:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_iface_cat((a, b));
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:523:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

fn ctrl_2_field_cat((a, b): (String, String)) -> String { a + &b }

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:536:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_field_cat((a, b));
    sink_string(r);
}

fn ctrl_2_elem_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:551:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_elem_cat((a, b));
    sink_string(r);
}

fn ctrl_2_ref_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:565:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:570:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_ref_cat((a, b));
    sink_string(r);
}

fn flow_part_first_bound_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_bound() {
    let _a = p("fixture.rs:585:8 flow_part_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:591:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:603:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_bound_cat((a, b));
        sink(r);
    }
}

fn flow_part_first_impl_arg_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_impl_arg() {
    let _a = p("fixture.rs:615:8 flow_part_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:621:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:633:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_impl_arg_cat((a, b));
        sink(r);
    }
}

fn flow_part_first_impl_ret_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_impl_ret() {
    let _a = p("fixture.rs:645:8 flow_part_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:652:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:664:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_impl_ret_cat((a, b));
        sink(r);
    }
}

fn flow_part_first_bound_dyn_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn flow_part_first_bound_dyn() {
    let _a = p("fixture.rs:676:8 flow_part_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:682:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:694:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let r = flow_part_first_bound_dyn_cat((a, b));
        sink(r);
    }
}

fn ctrl_1_bound_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:706:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:712:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:724:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_bound_cat((a, b));
        sink(r);
    }
}

fn ctrl_1_impl_arg_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:736:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:742:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:754:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_impl_arg_cat((a, b));
        sink(r);
    }
}

fn ctrl_1_impl_ret_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:766:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:773:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:785:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_impl_ret_cat((a, b));
        sink(r);
    }
}

fn ctrl_1_bound_dyn_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:797:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:803:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:815:8 CtxDynImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let r = ctrl_1_bound_dyn_cat((a, b));
        sink(r);
    }
}

fn flow_part_first_string_bound_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_bound() {
    let _a = p("fixture.rs:827:8 flow_part_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:833:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:845:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_bound_cat((a, b));
        sink_string(r);
    }
}

fn flow_part_first_string_impl_arg_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_impl_arg() {
    let _a = p("fixture.rs:857:8 flow_part_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:863:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:875:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_impl_arg_cat((a, b));
        sink_string(r);
    }
}

fn flow_part_first_string_impl_ret_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_impl_ret() {
    let _a = p("fixture.rs:887:8 flow_part_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:894:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:906:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_impl_ret_cat((a, b));
        sink_string(r);
    }
}

fn flow_part_first_string_bound_dyn_cat((a, b): (String, String)) -> String { a + &b }

pub fn flow_part_first_string_bound_dyn() {
    let _a = p("fixture.rs:918:8 flow_part_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:924:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:936:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = flow_part_first_string_bound_dyn_cat((a, b));
        sink_string(r);
    }
}

fn ctrl_2_bound_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:948:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:954:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:966:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_bound_cat((a, b));
        sink_string(r);
    }
}

fn ctrl_2_impl_arg_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:978:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:984:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:996:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_impl_arg_cat((a, b));
        sink_string(r);
    }
}

fn ctrl_2_impl_ret_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1008:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1015:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1027:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_impl_ret_cat((a, b));
        sink_string(r);
    }
}

fn ctrl_2_bound_dyn_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1039:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1045:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1057:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let r = ctrl_2_bound_dyn_cat((a, b));
        sink_string(r);
    }
}

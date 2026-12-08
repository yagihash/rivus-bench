use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

fn flow_ok_arm_call_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:15:4 flow_ok_arm_call_open");
    x
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:23:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_call_open(v);
    sink(r);
}

pub fn flow_ok_arm_call() {
    let _a = p("fixture.rs:38:8 flow_ok_arm_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_ok_arm_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:44:4 flow_ok_arm_generic_open");
    x
}

pub fn flow_ok_arm_generic() {
    let _a = p("fixture.rs:52:8 flow_ok_arm_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:58:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_generic_open(v);
    sink(r);
}

pub fn flow_ok_arm_file() {
    let _a = p("fixture.rs:74:8 flow_ok_arm_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_ok_arm_pkg() {
    let _a = p("fixture.rs:80:8 flow_ok_arm_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

fn flow_ok_arm_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:86:4 flow_ok_arm_closure_open");
    x
}

pub fn flow_ok_arm_closure() {
    let _a = p("fixture.rs:94:8 flow_ok_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:97:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_closure_open(v);
        sink(r);
    };
    ctx_cl();
}

fn flow_ok_arm_iface_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:114:4 flow_ok_arm_iface_open");
    x
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:129:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_iface_open(v);
        sink(r);
    }
}

pub fn flow_ok_arm_iface() {
    let _a = p("fixture.rs:145:8 flow_ok_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_ok_arm_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:152:4 flow_ok_arm_field_open");
    x
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_ok_arm_field() {
    let _a = p("fixture.rs:164:8 flow_ok_arm_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_field_open(v);
    sink(r);
}

fn flow_ok_arm_elem_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:183:4 flow_ok_arm_elem_open");
    x
}

pub fn flow_ok_arm_elem() {
    let _a = p("fixture.rs:191:8 flow_ok_arm_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_elem_open(v);
    sink(r);
}

fn flow_ok_arm_ref_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:209:4 flow_ok_arm_ref_open");
    x
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:217:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_ok_arm_ref() {
    let _a = p("fixture.rs:222:8 flow_ok_arm_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_ref_open(v);
    sink(r);
}

fn ctrl_1_call_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:241:4 ctrl_1_call_open");
    x
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:249:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_call_open(v);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:270:4 ctrl_1_generic_open");
    x
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:278:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:284:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_generic_open(v);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

fn ctrl_1_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:312:4 ctrl_1_closure_open");
    x
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:320:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:323:18 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_closure_open(v);
        sink(r);
    };
    ctx_cl();
}

fn ctrl_1_iface_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:340:4 ctrl_1_iface_open");
    x
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:355:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_iface_open(v);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:378:4 ctrl_1_field_open");
    x
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:390:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_field_open(v);
    sink(r);
}

fn ctrl_1_elem_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:409:4 ctrl_1_elem_open");
    x
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:417:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_elem_open(v);
    sink(r);
}

fn ctrl_1_ref_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:435:4 ctrl_1_ref_open");
    x
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:443:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:448:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_ref_open(v);
    sink(r);
}

fn flow_ok_arm_string_call_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:467:4 flow_ok_arm_string_call_open");
    x
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:475:8 ctx_call_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_call_open(v);
    sink_string(r);
}

pub fn flow_ok_arm_string_call() {
    let _a = p("fixture.rs:490:8 flow_ok_arm_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

fn flow_ok_arm_string_generic_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:496:4 flow_ok_arm_string_generic_open");
    x
}

pub fn flow_ok_arm_string_generic() {
    let _a = p("fixture.rs:504:8 flow_ok_arm_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:510:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_generic_open(v);
    sink_string(r);
}

pub fn flow_ok_arm_string_file() {
    let _a = p("fixture.rs:526:8 flow_ok_arm_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_ok_arm_string_pkg() {
    let _a = p("fixture.rs:532:8 flow_ok_arm_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

fn flow_ok_arm_string_closure_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:538:4 flow_ok_arm_string_closure_open");
    x
}

pub fn flow_ok_arm_string_closure() {
    let _a = p("fixture.rs:546:8 flow_ok_arm_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:549:18 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_string_closure_open(v);
        sink_string(r);
    };
    ctx_cl();
}

fn flow_ok_arm_string_iface_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:566:4 flow_ok_arm_string_iface_open");
    x
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:581:8 CtxImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_string_iface_open(v);
        sink_string(r);
    }
}

pub fn flow_ok_arm_string_iface() {
    let _a = p("fixture.rs:597:8 flow_ok_arm_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

fn flow_ok_arm_string_field_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:604:4 flow_ok_arm_string_field_open");
    x
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_ok_arm_string_field() {
    let _a = p("fixture.rs:616:8 flow_ok_arm_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_field_open(v);
    sink_string(r);
}

fn flow_ok_arm_string_elem_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:635:4 flow_ok_arm_string_elem_open");
    x
}

pub fn flow_ok_arm_string_elem() {
    let _a = p("fixture.rs:643:8 flow_ok_arm_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_elem_open(v);
    sink_string(r);
}

fn flow_ok_arm_string_ref_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:661:4 flow_ok_arm_string_ref_open");
    x
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:669:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_ok_arm_string_ref() {
    let _a = p("fixture.rs:674:8 flow_ok_arm_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_ref_open(v);
    sink_string(r);
}

fn ctrl_2_call_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:693:4 ctrl_2_call_open");
    x
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:701:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_call_open(v);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:716:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

fn ctrl_2_generic_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:722:4 ctrl_2_generic_open");
    x
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:730:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:736:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_generic_open(v);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:752:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:758:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

fn ctrl_2_closure_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:764:4 ctrl_2_closure_open");
    x
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:772:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:775:18 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_2_closure_open(v);
        sink_string(r);
    };
    ctx_cl();
}

fn ctrl_2_iface_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:792:4 ctrl_2_iface_open");
    x
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:807:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_2_iface_open(v);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:823:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

fn ctrl_2_field_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:830:4 ctrl_2_field_open");
    x
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:842:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_field_open(v);
    sink_string(r);
}

fn ctrl_2_elem_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:861:4 ctrl_2_elem_open");
    x
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:869:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_elem_open(v);
    sink_string(r);
}

fn ctrl_2_ref_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:887:4 ctrl_2_ref_open");
    x
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:895:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:900:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_ref_open(v);
    sink_string(r);
}

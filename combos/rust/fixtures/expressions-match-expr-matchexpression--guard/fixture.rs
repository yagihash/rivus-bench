use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_call() {
    let _a = p("fixture.rs:30:8 flow_guard_pass_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_guard_pass_generic() {
    let _a = p("fixture.rs:36:8 flow_guard_pass_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_file() {
    let _a = p("fixture.rs:58:8 flow_guard_pass_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_guard_pass_pkg() {
    let _a = p("fixture.rs:64:8 flow_guard_pass_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_guard_pass_closure() {
    let _a = p("fixture.rs:70:8 flow_guard_pass_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:73:18 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_guard_pass_iface() {
    let _a = p("fixture.rs:113:8 flow_guard_pass_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_guard_pass_field() {
    let _a = p("fixture.rs:124:8 flow_guard_pass_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_elem() {
    let _a = p("fixture.rs:143:8 flow_guard_pass_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:161:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_guard_pass_ref() {
    let _a = p("fixture.rs:166:8 flow_guard_pass_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:185:8 ctx_call_i");
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_call() {
    let _a = p("fixture.rs:200:8 flow_guard_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_guard_cond_generic() {
    let _a = p("fixture.rs:206:8 flow_guard_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:212:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_file() {
    let _a = p("fixture.rs:228:8 flow_guard_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_guard_cond_pkg() {
    let _a = p("fixture.rs:234:8 flow_guard_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_guard_cond_closure() {
    let _a = p("fixture.rs:240:8 flow_guard_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        let g: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:267:8 CtxImplI::run");
        let g: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_guard_cond_iface() {
    let _a = p("fixture.rs:283:8 flow_guard_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_guard_cond_field() {
    let _a = p("fixture.rs:294:8 flow_guard_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_elem() {
    let _a = p("fixture.rs:313:8 flow_guard_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:331:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_guard_cond_ref() {
    let _a = p("fixture.rs:336:8 flow_guard_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:355:8 ctx_call_c");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:370:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:376:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:382:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:398:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:404:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:410:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:413:18 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:437:8 CtxImplC::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:453:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:464:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:483:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:501:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:506:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:525:8 ctx_call_se");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_call() {
    let _a = p("fixture.rs:540:8 flow_guard_pass_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_guard_pass_string_generic() {
    let _a = p("fixture.rs:546:8 flow_guard_pass_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:552:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_file() {
    let _a = p("fixture.rs:568:8 flow_guard_pass_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_guard_pass_string_pkg() {
    let _a = p("fixture.rs:574:8 flow_guard_pass_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_guard_pass_string_closure() {
    let _a = p("fixture.rs:580:8 flow_guard_pass_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:583:18 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:607:8 CtxImplSE::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_guard_pass_string_iface() {
    let _a = p("fixture.rs:623:8 flow_guard_pass_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_guard_pass_string_field() {
    let _a = p("fixture.rs:634:8 flow_guard_pass_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_elem() {
    let _a = p("fixture.rs:653:8 flow_guard_pass_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:671:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_guard_pass_string_ref() {
    let _a = p("fixture.rs:676:8 flow_guard_pass_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:695:8 ctx_call_sc");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:710:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:716:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:722:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:738:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:744:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:750:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:753:18 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:777:8 CtxImplSC::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:793:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:804:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:823:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:841:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:846:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

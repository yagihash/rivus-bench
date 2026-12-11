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
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_matched_call() {
    let _a = p("fixture.rs:32:8 flow_else_matched_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_else_matched_generic() {
    let _a = p("fixture.rs:38:8 flow_else_matched_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_matched_file() {
    let _a = p("fixture.rs:62:8 flow_else_matched_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_else_matched_pkg() {
    let _a = p("fixture.rs:68:8 flow_else_matched_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_else_matched_closure() {
    let _a = p("fixture.rs:74:8 flow_else_matched_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:77:18 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_iface() {
    let _a = p("fixture.rs:121:8 flow_else_matched_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_else_matched_field() {
    let _a = p("fixture.rs:132:8 flow_else_matched_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_matched_elem() {
    let _a = p("fixture.rs:153:8 flow_else_matched_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:173:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_else_matched_ref() {
    let _a = p("fixture.rs:178:8 flow_else_matched_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_call_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_diverge_call() {
    let _a = p("fixture.rs:216:8 flow_else_diverge_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_else_diverge_generic() {
    let _a = p("fixture.rs:222:8 flow_else_diverge_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:228:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_diverge_file() {
    let _a = p("fixture.rs:246:8 flow_else_diverge_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_else_diverge_pkg() {
    let _a = p("fixture.rs:252:8 flow_else_diverge_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_else_diverge_closure() {
    let _a = p("fixture.rs:258:8 flow_else_diverge_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:287:8 CtxImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_iface() {
    let _a = p("fixture.rs:305:8 flow_else_diverge_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_else_diverge_field() {
    let _a = p("fixture.rs:316:8 flow_else_diverge_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_diverge_elem() {
    let _a = p("fixture.rs:337:8 flow_else_diverge_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:357:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_else_diverge_ref() {
    let _a = p("fixture.rs:362:8 flow_else_diverge_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:383:8 ctx_call_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:400:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:406:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:430:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:436:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:442:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:445:18 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:471:8 CtxImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:489:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:500:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:521:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:541:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:546:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:567:8 ctx_call_se");
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_matched_string_call() {
    let _a = p("fixture.rs:584:8 flow_else_matched_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_else_matched_string_generic() {
    let _a = p("fixture.rs:590:8 flow_else_matched_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:596:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_matched_string_file() {
    let _a = p("fixture.rs:614:8 flow_else_matched_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_else_matched_string_pkg() {
    let _a = p("fixture.rs:620:8 flow_else_matched_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_else_matched_string_closure() {
    let _a = p("fixture.rs:626:8 flow_else_matched_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:629:18 closure");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:655:8 CtxImplSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn flow_else_matched_string_iface() {
    let _a = p("fixture.rs:673:8 flow_else_matched_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_else_matched_string_field() {
    let _a = p("fixture.rs:684:8 flow_else_matched_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_matched_string_elem() {
    let _a = p("fixture.rs:705:8 flow_else_matched_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:725:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_else_matched_string_ref() {
    let _a = p("fixture.rs:730:8 flow_else_matched_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:751:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:768:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:774:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:780:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:798:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:804:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:810:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:813:18 closure");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:839:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:857:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:868:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:889:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:909:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:914:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_matched_bound() {
    let _a = p("fixture.rs:935:8 flow_else_matched_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:941:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:953:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_impl_arg() {
    let _a = p("fixture.rs:971:8 flow_else_matched_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:977:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:989:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_impl_ret() {
    let _a = p("fixture.rs:1007:8 flow_else_matched_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1014:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1026:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_bound_dyn() {
    let _a = p("fixture.rs:1044:8 flow_else_matched_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1050:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1062:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_bound() {
    let _a = p("fixture.rs:1080:8 flow_else_diverge_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1086:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1098:8 CtxBoundImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_impl_arg() {
    let _a = p("fixture.rs:1116:8 flow_else_diverge_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1122:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1134:8 CtxImplArgImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_impl_ret() {
    let _a = p("fixture.rs:1152:8 flow_else_diverge_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1159:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1171:8 CtxMakeImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_bound_dyn() {
    let _a = p("fixture.rs:1189:8 flow_else_diverge_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1195:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1207:8 CtxDynImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1225:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1231:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1243:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1261:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1267:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1279:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1297:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1304:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1316:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1334:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1340:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1352:8 CtxDynImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_string_bound() {
    let _a = p("fixture.rs:1370:8 flow_else_matched_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1376:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1388:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn flow_else_matched_string_impl_arg() {
    let _a = p("fixture.rs:1406:8 flow_else_matched_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1412:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1424:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn flow_else_matched_string_impl_ret() {
    let _a = p("fixture.rs:1442:8 flow_else_matched_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1449:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1461:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn flow_else_matched_string_bound_dyn() {
    let _a = p("fixture.rs:1479:8 flow_else_matched_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1485:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1497:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1515:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1521:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1533:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1551:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1557:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1569:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1587:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1594:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1606:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1624:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1630:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1642:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

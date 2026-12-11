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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_call() {
    let _a = p("fixture.rs:32:8 flow_while_body_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_while_body_generic() {
    let _a = p("fixture.rs:38:8 flow_while_body_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_file() {
    let _a = p("fixture.rs:62:8 flow_while_body_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_while_body_pkg() {
    let _a = p("fixture.rs:68:8 flow_while_body_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_while_body_closure() {
    let _a = p("fixture.rs:74:8 flow_while_body_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:77:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_body_iface() {
    let _a = p("fixture.rs:121:8 flow_while_body_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_while_body_field() {
    let _a = p("fixture.rs:132:8 flow_while_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_elem() {
    let _a = p("fixture.rs:153:8 flow_while_body_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:173:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_while_body_ref() {
    let _a = p("fixture.rs:178:8 flow_while_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_call_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_call() {
    let _a = p("fixture.rs:216:8 flow_while_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_while_cond_generic() {
    let _a = p("fixture.rs:222:8 flow_while_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:228:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_file() {
    let _a = p("fixture.rs:246:8 flow_while_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_while_cond_pkg() {
    let _a = p("fixture.rs:252:8 flow_while_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_while_cond_closure() {
    let _a = p("fixture.rs:258:8 flow_while_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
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
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_iface() {
    let _a = p("fixture.rs:305:8 flow_while_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_while_cond_field() {
    let _a = p("fixture.rs:316:8 flow_while_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_elem() {
    let _a = p("fixture.rs:337:8 flow_while_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:357:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_while_cond_ref() {
    let _a = p("fixture.rs:362:8 flow_while_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:383:8 ctx_call_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:521:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:567:8 ctx_call_sc");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:584:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:590:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:596:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:614:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:620:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:626:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:629:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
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
        let _a = p("fixture.rs:655:8 CtxImplSC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:673:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:684:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:705:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:725:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:730:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn flow_while_body_bound() {
    let _a = p("fixture.rs:751:8 flow_while_body_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:757:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:769:8 CtxBoundImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_body_impl_arg() {
    let _a = p("fixture.rs:787:8 flow_while_body_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:793:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:805:8 CtxImplArgImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_body_impl_ret() {
    let _a = p("fixture.rs:823:8 flow_while_body_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:830:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:842:8 CtxMakeImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_body_bound_dyn() {
    let _a = p("fixture.rs:860:8 flow_while_body_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:866:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:878:8 CtxDynImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_bound() {
    let _a = p("fixture.rs:896:8 flow_while_cond_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:902:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:914:8 CtxBoundImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_impl_arg() {
    let _a = p("fixture.rs:932:8 flow_while_cond_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:938:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:950:8 CtxImplArgImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_impl_ret() {
    let _a = p("fixture.rs:968:8 flow_while_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:975:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:987:8 CtxMakeImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_bound_dyn() {
    let _a = p("fixture.rs:1005:8 flow_while_cond_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1011:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1023:8 CtxDynImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1041:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1047:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1059:8 CtxBoundImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1077:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1083:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1095:8 CtxImplArgImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1113:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1120:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1132:8 CtxMakeImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1150:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1156:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1168:8 CtxDynImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1186:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1192:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1204:8 CtxBoundImplSC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1222:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1228:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1240:8 CtxImplArgImplSC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1258:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1265:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1277:8 CtxMakeImplSC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1295:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1301:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1313:8 CtxDynImplSC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = "c10".to_string();
            i += 1;
        }
        sink_string(x);
    }
}

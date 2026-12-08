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
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_end_call() {
    let _a = p("fixture.rs:29:8 flow_block_end_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_block_end_generic() {
    let _a = p("fixture.rs:35:8 flow_block_end_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_end_file() {
    let _a = p("fixture.rs:56:8 flow_block_end_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_block_end_pkg() {
    let _a = p("fixture.rs:62:8 flow_block_end_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_block_end_closure() {
    let _a = p("fixture.rs:68:8 flow_block_end_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:71:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            if k {
                break 'b;
            }
            x = ctx_src;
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
        let _a = p("fixture.rs:94:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            if k {
                break 'b;
            }
            x = ctx_src;
        }
        sink(x);
    }
}

pub fn flow_block_end_iface() {
    let _a = p("fixture.rs:109:8 flow_block_end_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_block_end_field() {
    let _a = p("fixture.rs:120:8 flow_block_end_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_end_elem() {
    let _a = p("fixture.rs:138:8 flow_block_end_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:155:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_block_end_ref() {
    let _a = p("fixture.rs:160:8 flow_block_end_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:178:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_call() {
    let _a = p("fixture.rs:192:8 flow_block_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_block_cond_generic() {
    let _a = p("fixture.rs:198:8 flow_block_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:204:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_file() {
    let _a = p("fixture.rs:219:8 flow_block_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_block_cond_pkg() {
    let _a = p("fixture.rs:225:8 flow_block_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_block_cond_closure() {
    let _a = p("fixture.rs:231:8 flow_block_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:234:18 closure");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            if k {
                break 'b;
            }
            x = 10;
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
        let _a = p("fixture.rs:257:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            if k {
                break 'b;
            }
            x = 10;
        }
        sink(x);
    }
}

pub fn flow_block_cond_iface() {
    let _a = p("fixture.rs:272:8 flow_block_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_block_cond_field() {
    let _a = p("fixture.rs:283:8 flow_block_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_elem() {
    let _a = p("fixture.rs:301:8 flow_block_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:318:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_block_cond_ref() {
    let _a = p("fixture.rs:323:8 flow_block_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:341:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:355:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:361:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:367:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:382:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:388:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:394:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:397:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            if k {
                break 'b;
            }
            x = 10;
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
        let _a = p("fixture.rs:420:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            if k {
                break 'b;
            }
            x = 10;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:435:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:446:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:464:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:481:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:486:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:504:8 ctx_call_se");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_end_string_call() {
    let _a = p("fixture.rs:518:8 flow_block_end_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_block_end_string_generic() {
    let _a = p("fixture.rs:524:8 flow_block_end_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:530:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_end_string_file() {
    let _a = p("fixture.rs:545:8 flow_block_end_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_block_end_string_pkg() {
    let _a = p("fixture.rs:551:8 flow_block_end_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_block_end_string_closure() {
    let _a = p("fixture.rs:557:8 flow_block_end_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:560:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            if k {
                break 'b;
            }
            x = ctx_src;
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
        let _a = p("fixture.rs:583:8 CtxImplSE::run");
        let k: bool = d() || 30 < 0;
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            if k {
                break 'b;
            }
            x = ctx_src;
        }
        sink_string(x);
    }
}

pub fn flow_block_end_string_iface() {
    let _a = p("fixture.rs:598:8 flow_block_end_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_block_end_string_field() {
    let _a = p("fixture.rs:609:8 flow_block_end_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_end_string_elem() {
    let _a = p("fixture.rs:627:8 flow_block_end_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:644:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_block_end_string_ref() {
    let _a = p("fixture.rs:649:8 flow_block_end_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:667:8 ctx_call_sc");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:681:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:687:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:693:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:708:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:714:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:720:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:723:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            if k {
                break 'b;
            }
            x = "c10".to_string();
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
        let _a = p("fixture.rs:746:8 CtxImplSC::run");
        let k: bool = d() || 30 < 0;
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            if k {
                break 'b;
            }
            x = "c10".to_string();
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:761:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:772:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:790:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:807:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:812:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}

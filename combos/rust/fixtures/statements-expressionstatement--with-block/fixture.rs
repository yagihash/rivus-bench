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
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_write_call() {
    let _a = p("fixture.rs:25:8 flow_block_write_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_block_write_generic() {
    let _a = p("fixture.rs:31:8 flow_block_write_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:37:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_write_file() {
    let _a = p("fixture.rs:48:8 flow_block_write_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_block_write_pkg() {
    let _a = p("fixture.rs:54:8 flow_block_write_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_block_write_closure() {
    let _a = p("fixture.rs:60:8 flow_block_write_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:63:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || 30 < 0 {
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
        let _a = p("fixture.rs:82:8 CtxImplE::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || 30 < 0 {
            x = ctx_src;
        }
        sink(x);
    }
}

pub fn flow_block_write_iface() {
    let _a = p("fixture.rs:93:8 flow_block_write_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_block_write_field() {
    let _a = p("fixture.rs:104:8 flow_block_write_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_block_write_elem() {
    let _a = p("fixture.rs:118:8 flow_block_write_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:131:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_block_write_ref() {
    let _a = p("fixture.rs:136:8 flow_block_write_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:150:8 ctx_call_i");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_call() {
    let _a = p("fixture.rs:160:8 flow_block_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_block_cond_generic() {
    let _a = p("fixture.rs:166:8 flow_block_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:172:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_file() {
    let _a = p("fixture.rs:183:8 flow_block_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_block_cond_pkg() {
    let _a = p("fixture.rs:189:8 flow_block_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_block_cond_closure() {
    let _a = p("fixture.rs:195:8 flow_block_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:198:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || ctx_src < 0 {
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
        let _a = p("fixture.rs:217:8 CtxImplI::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || ctx_src < 0 {
            x = 10;
        }
        sink(x);
    }
}

pub fn flow_block_cond_iface() {
    let _a = p("fixture.rs:228:8 flow_block_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_block_cond_field() {
    let _a = p("fixture.rs:239:8 flow_block_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond_elem() {
    let _a = p("fixture.rs:253:8 flow_block_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:266:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_block_cond_ref() {
    let _a = p("fixture.rs:271:8 flow_block_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:285:8 ctx_call_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:295:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:301:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:307:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:318:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:324:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:330:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:333:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if d() || 30 < 0 {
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
        let _a = p("fixture.rs:352:8 CtxImplC::run");
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if d() || 30 < 0 {
            x = 10;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:363:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:374:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:388:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:401:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:406:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:420:8 ctx_call_se");
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_write_string_call() {
    let _a = p("fixture.rs:430:8 flow_block_write_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_block_write_string_generic() {
    let _a = p("fixture.rs:436:8 flow_block_write_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:442:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_write_string_file() {
    let _a = p("fixture.rs:453:8 flow_block_write_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_block_write_string_pkg() {
    let _a = p("fixture.rs:459:8 flow_block_write_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_block_write_string_closure() {
    let _a = p("fixture.rs:465:8 flow_block_write_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:468:18 closure");
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        if d() || 30 < 0 {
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
        let _a = p("fixture.rs:487:8 CtxImplSE::run");
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        if d() || 30 < 0 {
            x = ctx_src;
        }
        sink_string(x);
    }
}

pub fn flow_block_write_string_iface() {
    let _a = p("fixture.rs:498:8 flow_block_write_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_block_write_string_field() {
    let _a = p("fixture.rs:509:8 flow_block_write_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn flow_block_write_string_elem() {
    let _a = p("fixture.rs:523:8 flow_block_write_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:536:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_block_write_string_ref() {
    let _a = p("fixture.rs:541:8 flow_block_write_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:555:8 ctx_call_sc");
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:565:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:571:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:577:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:588:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:594:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:600:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:603:18 closure");
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        if d() || 30 < 0 {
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
        let _a = p("fixture.rs:622:8 CtxImplSC::run");
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        if d() || 30 < 0 {
            x = "c10".to_string();
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:633:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:644:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:658:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:671:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:676:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}

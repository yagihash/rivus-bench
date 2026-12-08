use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    x
}

pub fn flow_block_write_call() {
    let _a = p("fixture.rs:25:8 flow_block_write_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_write_generic() {
    let _a = p("fixture.rs:32:8 flow_block_write_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:39:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    x
}

pub fn flow_block_write_file() {
    let _a = p("fixture.rs:50:8 flow_block_write_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_write_pkg() {
    let _a = p("fixture.rs:57:8 flow_block_write_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_write_closure() {
    let _a = p("fixture.rs:64:8 flow_block_write_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:67:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || 30 < 0 {
            x = ctx_src;
        }
        x
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:87:8 CtxImplE::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || 30 < 0 {
            x = ctx_src;
        }
        x
    }
}

pub fn flow_block_write_iface() {
    let _a = p("fixture.rs:98:8 flow_block_write_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:111:8 CtxBoxE::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || 30 < 0 {
            x = ctx_src;
        }
        self.f = x;
    }
}

pub fn flow_block_write_field() {
    let _a = p("fixture.rs:122:8 flow_block_write_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:131:8 ctx_elem_e");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    [x]
}

pub fn flow_block_write_elem() {
    let _a = p("fixture.rs:141:8 flow_block_write_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:149:8 ctx_out_e");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    *ctx_o = x;
}

pub fn flow_block_write_ref() {
    let _a = p("fixture.rs:159:8 flow_block_write_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:168:8 ctx_call_i");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    x
}

pub fn flow_block_cond_call() {
    let _a = p("fixture.rs:178:8 flow_block_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_cond_generic() {
    let _a = p("fixture.rs:185:8 flow_block_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:192:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    x
}

pub fn flow_block_cond_file() {
    let _a = p("fixture.rs:203:8 flow_block_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_cond_pkg() {
    let _a = p("fixture.rs:210:8 flow_block_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_block_cond_closure() {
    let _a = p("fixture.rs:217:8 flow_block_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:220:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || ctx_src < 0 {
            x = 10;
        }
        x
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:240:8 CtxImplI::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || ctx_src < 0 {
            x = 10;
        }
        x
    }
}

pub fn flow_block_cond_iface() {
    let _a = p("fixture.rs:251:8 flow_block_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:264:8 CtxBoxI::run");
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if d() || ctx_src < 0 {
            x = 10;
        }
        self.f = x;
    }
}

pub fn flow_block_cond_field() {
    let _a = p("fixture.rs:275:8 flow_block_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:284:8 ctx_elem_i");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    [x]
}

pub fn flow_block_cond_elem() {
    let _a = p("fixture.rs:294:8 flow_block_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:302:8 ctx_out_i");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    *ctx_o = x;
}

pub fn flow_block_cond_ref() {
    let _a = p("fixture.rs:312:8 flow_block_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:321:8 ctx_call_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:331:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:338:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:345:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:356:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:363:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:370:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:373:18 closure");
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if d() || 30 < 0 {
            x = 10;
        }
        x
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:393:8 CtxImplC::run");
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if d() || 30 < 0 {
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:404:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:417:8 CtxBoxC::run");
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if d() || 30 < 0 {
            x = 10;
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:428:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:437:8 ctx_elem_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:447:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:455:8 ctx_out_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:465:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

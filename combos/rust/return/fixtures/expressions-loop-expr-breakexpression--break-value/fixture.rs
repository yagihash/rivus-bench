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
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    x
}

pub fn flow_value_break_call() {
    let _a = p("fixture.rs:28:8 flow_value_break_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_break_generic() {
    let _a = p("fixture.rs:35:8 flow_value_break_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    x
}

pub fn flow_value_break_file() {
    let _a = p("fixture.rs:56:8 flow_value_break_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_break_pkg() {
    let _a = p("fixture.rs:63:8 flow_value_break_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_break_closure() {
    let _a = p("fixture.rs:70:8 flow_value_break_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:73:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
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
        let _a = p("fixture.rs:96:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        x
    }
}

pub fn flow_value_break_iface() {
    let _a = p("fixture.rs:110:8 flow_value_break_iface");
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
        let _a = p("fixture.rs:123:8 CtxBoxE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        self.f = x;
    }
}

pub fn flow_value_break_field() {
    let _a = p("fixture.rs:137:8 flow_value_break_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:146:8 ctx_elem_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    [x]
}

pub fn flow_value_break_elem() {
    let _a = p("fixture.rs:159:8 flow_value_break_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:167:8 ctx_out_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    *ctx_o = x;
}

pub fn flow_value_break_ref() {
    let _a = p("fixture.rs:180:8 flow_value_break_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:189:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    x
}

pub fn flow_value_cond_call() {
    let _a = p("fixture.rs:202:8 flow_value_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_cond_generic() {
    let _a = p("fixture.rs:209:8 flow_value_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:216:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    x
}

pub fn flow_value_cond_file() {
    let _a = p("fixture.rs:230:8 flow_value_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_cond_pkg() {
    let _a = p("fixture.rs:237:8 flow_value_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_cond_closure() {
    let _a = p("fixture.rs:244:8 flow_value_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:247:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:270:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
    }
}

pub fn flow_value_cond_iface() {
    let _a = p("fixture.rs:284:8 flow_value_cond_iface");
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
        let _a = p("fixture.rs:297:8 CtxBoxI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        self.f = x;
    }
}

pub fn flow_value_cond_field() {
    let _a = p("fixture.rs:311:8 flow_value_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:320:8 ctx_elem_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    [x]
}

pub fn flow_value_cond_elem() {
    let _a = p("fixture.rs:333:8 flow_value_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:341:8 ctx_out_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    *ctx_o = x;
}

pub fn flow_value_cond_ref() {
    let _a = p("fixture.rs:354:8 flow_value_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:363:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:376:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:383:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:390:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:404:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:411:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:418:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:421:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:444:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:458:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:471:8 CtxBoxC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:485:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:494:8 ctx_elem_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:507:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:515:8 ctx_out_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:528:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

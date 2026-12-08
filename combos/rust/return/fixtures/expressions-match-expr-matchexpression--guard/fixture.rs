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
    x
}

pub fn flow_guard_pass_call() {
    let _a = p("fixture.rs:30:8 flow_guard_pass_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_pass_generic() {
    let _a = p("fixture.rs:37:8 flow_guard_pass_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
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
    x
}

pub fn flow_guard_pass_file() {
    let _a = p("fixture.rs:60:8 flow_guard_pass_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_pass_pkg() {
    let _a = p("fixture.rs:67:8 flow_guard_pass_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_pass_closure() {
    let _a = p("fixture.rs:74:8 flow_guard_pass_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:77:18 closure");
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
        let _a = p("fixture.rs:102:8 CtxImplE::run");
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
        x
    }
}

pub fn flow_guard_pass_iface() {
    let _a = p("fixture.rs:118:8 flow_guard_pass_iface");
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
        let _a = p("fixture.rs:131:8 CtxBoxE::run");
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
        self.f = x;
    }
}

pub fn flow_guard_pass_field() {
    let _a = p("fixture.rs:147:8 flow_guard_pass_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:156:8 ctx_elem_e");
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
    [x]
}

pub fn flow_guard_pass_elem() {
    let _a = p("fixture.rs:171:8 flow_guard_pass_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:179:8 ctx_out_e");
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
    *ctx_o = x;
}

pub fn flow_guard_pass_ref() {
    let _a = p("fixture.rs:194:8 flow_guard_pass_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:203:8 ctx_call_i");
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
    x
}

pub fn flow_guard_cond_call() {
    let _a = p("fixture.rs:218:8 flow_guard_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_cond_generic() {
    let _a = p("fixture.rs:225:8 flow_guard_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:232:8 ctx_gen_i");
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
    x
}

pub fn flow_guard_cond_file() {
    let _a = p("fixture.rs:248:8 flow_guard_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_cond_pkg() {
    let _a = p("fixture.rs:255:8 flow_guard_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_guard_cond_closure() {
    let _a = p("fixture.rs:262:8 flow_guard_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:265:18 closure");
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
        let _a = p("fixture.rs:290:8 CtxImplI::run");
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
        x
    }
}

pub fn flow_guard_cond_iface() {
    let _a = p("fixture.rs:306:8 flow_guard_cond_iface");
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
        let _a = p("fixture.rs:319:8 CtxBoxI::run");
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
        self.f = x;
    }
}

pub fn flow_guard_cond_field() {
    let _a = p("fixture.rs:335:8 flow_guard_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:344:8 ctx_elem_i");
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
    [x]
}

pub fn flow_guard_cond_elem() {
    let _a = p("fixture.rs:359:8 flow_guard_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:367:8 ctx_out_i");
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
    *ctx_o = x;
}

pub fn flow_guard_cond_ref() {
    let _a = p("fixture.rs:382:8 flow_guard_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:391:8 ctx_call_c");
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
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:406:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:413:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:420:8 ctx_gen_c");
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
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:436:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:443:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:450:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:453:18 closure");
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
        let _a = p("fixture.rs:478:8 CtxImplC::run");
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
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:494:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:507:8 CtxBoxC::run");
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
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:523:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:532:8 ctx_elem_c");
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
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:547:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:555:8 ctx_out_c");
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
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:570:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

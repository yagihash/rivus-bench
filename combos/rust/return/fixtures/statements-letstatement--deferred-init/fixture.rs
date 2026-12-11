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
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    x
}

pub fn flow_init_then_call() {
    let _a = p("fixture.rs:27:8 flow_init_then_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_then_generic() {
    let _a = p("fixture.rs:34:8 flow_init_then_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    x
}

pub fn flow_init_then_file() {
    let _a = p("fixture.rs:54:8 flow_init_then_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_then_pkg() {
    let _a = p("fixture.rs:61:8 flow_init_then_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_then_closure() {
    let _a = p("fixture.rs:68:8 flow_init_then_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:71:18 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:93:8 CtxImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_then_iface() {
    let _a = p("fixture.rs:106:8 flow_init_then_iface");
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
        let _a = p("fixture.rs:119:8 CtxBoxE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        self.f = x;
    }
}

pub fn flow_init_then_field() {
    let _a = p("fixture.rs:132:8 flow_init_then_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:141:8 ctx_elem_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    [x]
}

pub fn flow_init_then_elem() {
    let _a = p("fixture.rs:153:8 flow_init_then_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:161:8 ctx_out_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    *ctx_o = x;
}

pub fn flow_init_then_ref() {
    let _a = p("fixture.rs:173:8 flow_init_then_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:182:8 ctx_call_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    x
}

pub fn flow_init_cond_call() {
    let _a = p("fixture.rs:194:8 flow_init_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_cond_generic() {
    let _a = p("fixture.rs:201:8 flow_init_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:208:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    x
}

pub fn flow_init_cond_file() {
    let _a = p("fixture.rs:221:8 flow_init_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_cond_pkg() {
    let _a = p("fixture.rs:228:8 flow_init_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_init_cond_closure() {
    let _a = p("fixture.rs:235:8 flow_init_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:238:18 closure");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:260:8 CtxImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_cond_iface() {
    let _a = p("fixture.rs:273:8 flow_init_cond_iface");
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
        let _a = p("fixture.rs:286:8 CtxBoxI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        self.f = x;
    }
}

pub fn flow_init_cond_field() {
    let _a = p("fixture.rs:299:8 flow_init_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:308:8 ctx_elem_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    [x]
}

pub fn flow_init_cond_elem() {
    let _a = p("fixture.rs:320:8 flow_init_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:328:8 ctx_out_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    *ctx_o = x;
}

pub fn flow_init_cond_ref() {
    let _a = p("fixture.rs:340:8 flow_init_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:349:8 ctx_call_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:361:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:368:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:375:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:388:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:395:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:402:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:405:18 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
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
        let _a = p("fixture.rs:427:8 CtxImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:440:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:453:8 CtxBoxC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:466:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:475:8 ctx_elem_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:487:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:495:8 ctx_out_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:507:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_init_then_bound() {
    let _a = p("fixture.rs:516:8 flow_init_then_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:523:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:535:8 CtxBoundImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_then_impl_arg() {
    let _a = p("fixture.rs:548:8 flow_init_then_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:555:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:567:8 CtxImplArgImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_then_impl_ret() {
    let _a = p("fixture.rs:580:8 flow_init_then_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:588:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:600:8 CtxMakeImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_then_bound_dyn() {
    let _a = p("fixture.rs:613:8 flow_init_then_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:620:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:632:8 CtxDynImplE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_cond_bound() {
    let _a = p("fixture.rs:645:8 flow_init_cond_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:652:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:664:8 CtxBoundImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_cond_impl_arg() {
    let _a = p("fixture.rs:677:8 flow_init_cond_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:684:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:696:8 CtxImplArgImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_cond_impl_ret() {
    let _a = p("fixture.rs:709:8 flow_init_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:717:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:729:8 CtxMakeImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn flow_init_cond_bound_dyn() {
    let _a = p("fixture.rs:742:8 flow_init_cond_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:749:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:761:8 CtxDynImplI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        x
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:774:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:781:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:793:8 CtxBoundImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:806:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:813:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:825:8 CtxImplArgImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:838:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:846:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:858:8 CtxMakeImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:871:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:878:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:890:8 CtxDynImplC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        x
    }
}

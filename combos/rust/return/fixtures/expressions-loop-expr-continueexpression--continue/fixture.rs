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
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    x
}

pub fn flow_continue_rest_call() {
    let _a = p("fixture.rs:31:8 flow_continue_rest_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_rest_generic() {
    let _a = p("fixture.rs:38:8 flow_continue_rest_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    x
}

pub fn flow_continue_rest_file() {
    let _a = p("fixture.rs:62:8 flow_continue_rest_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_rest_pkg() {
    let _a = p("fixture.rs:69:8 flow_continue_rest_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_rest_closure() {
    let _a = p("fixture.rs:76:8 flow_continue_rest_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:79:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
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
        let _a = p("fixture.rs:105:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        x
    }
}

pub fn flow_continue_rest_iface() {
    let _a = p("fixture.rs:122:8 flow_continue_rest_iface");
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
        let _a = p("fixture.rs:135:8 CtxBoxE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        self.f = x;
    }
}

pub fn flow_continue_rest_field() {
    let _a = p("fixture.rs:152:8 flow_continue_rest_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:161:8 ctx_elem_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    [x]
}

pub fn flow_continue_rest_elem() {
    let _a = p("fixture.rs:177:8 flow_continue_rest_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:185:8 ctx_out_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    *ctx_o = x;
}

pub fn flow_continue_rest_ref() {
    let _a = p("fixture.rs:201:8 flow_continue_rest_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:210:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    x
}

pub fn flow_continue_cond_call() {
    let _a = p("fixture.rs:226:8 flow_continue_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_cond_generic() {
    let _a = p("fixture.rs:233:8 flow_continue_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:240:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    x
}

pub fn flow_continue_cond_file() {
    let _a = p("fixture.rs:257:8 flow_continue_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_cond_pkg() {
    let _a = p("fixture.rs:264:8 flow_continue_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_cond_closure() {
    let _a = p("fixture.rs:271:8 flow_continue_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:274:18 closure");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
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
        let _a = p("fixture.rs:300:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn flow_continue_cond_iface() {
    let _a = p("fixture.rs:317:8 flow_continue_cond_iface");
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
        let _a = p("fixture.rs:330:8 CtxBoxI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        self.f = x;
    }
}

pub fn flow_continue_cond_field() {
    let _a = p("fixture.rs:347:8 flow_continue_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:356:8 ctx_elem_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    [x]
}

pub fn flow_continue_cond_elem() {
    let _a = p("fixture.rs:372:8 flow_continue_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:380:8 ctx_out_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    *ctx_o = x;
}

pub fn flow_continue_cond_ref() {
    let _a = p("fixture.rs:396:8 flow_continue_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:405:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:421:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:428:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:435:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:452:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:459:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:466:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:469:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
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
        let _a = p("fixture.rs:495:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:512:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:525:8 CtxBoxC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:542:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:551:8 ctx_elem_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:567:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:575:8 ctx_out_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:591:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_continue_rest_bound() {
    let _a = p("fixture.rs:600:8 flow_continue_rest_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:607:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:619:8 CtxBoundImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        x
    }
}

pub fn flow_continue_rest_impl_arg() {
    let _a = p("fixture.rs:636:8 flow_continue_rest_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:643:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:655:8 CtxImplArgImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        x
    }
}

pub fn flow_continue_rest_impl_ret() {
    let _a = p("fixture.rs:672:8 flow_continue_rest_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:680:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:692:8 CtxMakeImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        x
    }
}

pub fn flow_continue_rest_bound_dyn() {
    let _a = p("fixture.rs:709:8 flow_continue_rest_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:716:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:728:8 CtxDynImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        x
    }
}

pub fn flow_continue_cond_bound() {
    let _a = p("fixture.rs:745:8 flow_continue_cond_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:752:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:764:8 CtxBoundImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn flow_continue_cond_impl_arg() {
    let _a = p("fixture.rs:781:8 flow_continue_cond_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:788:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:800:8 CtxImplArgImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn flow_continue_cond_impl_ret() {
    let _a = p("fixture.rs:817:8 flow_continue_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:825:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:837:8 CtxMakeImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn flow_continue_cond_bound_dyn() {
    let _a = p("fixture.rs:854:8 flow_continue_cond_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:861:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:873:8 CtxDynImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:890:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:897:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:909:8 CtxBoundImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:926:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:933:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:945:8 CtxImplArgImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:962:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:970:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:982:8 CtxMakeImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:999:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1006:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1018:8 CtxDynImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        x
    }
}

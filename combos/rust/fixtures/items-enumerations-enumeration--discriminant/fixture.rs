use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn flow_select_call() {
    let _a = p("fixture.rs:33:8 flow_select_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_select_generic() {
    let _a = p("fixture.rs:39:8 flow_select_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:45:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn flow_select_file() {
    let _a = p("fixture.rs:64:8 flow_select_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_select_pkg() {
    let _a = p("fixture.rs:70:8 flow_select_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_select_closure() {
    let _a = p("fixture.rs:76:8 flow_select_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:79:18 closure");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:106:8 CtxImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn flow_select_iface() {
    let _a = p("fixture.rs:125:8 flow_select_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_select_field() {
    let _a = p("fixture.rs:136:8 flow_select_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn flow_select_elem() {
    let _a = p("fixture.rs:158:8 flow_select_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:179:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_select_ref() {
    let _a = p("fixture.rs:184:8 flow_select_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:206:8 ctx_call_c");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:224:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:230:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:236:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:255:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:261:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:267:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:270:18 closure");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:297:8 CtxImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:316:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:327:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:349:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:370:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:375:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn flow_select_bound() {
    let _a = p("fixture.rs:397:8 flow_select_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:403:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:415:8 CtxBoundImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn flow_select_impl_arg() {
    let _a = p("fixture.rs:434:8 flow_select_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:440:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:452:8 CtxImplArgImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn flow_select_impl_ret() {
    let _a = p("fixture.rs:471:8 flow_select_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:478:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:490:8 CtxMakeImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn flow_select_bound_dyn() {
    let _a = p("fixture.rs:509:8 flow_select_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:515:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:527:8 CtxDynImplI::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = ctx_src & 1;
        let u: i64 = 20;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:546:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:552:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:564:8 CtxBoundImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:583:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:589:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:601:8 CtxImplArgImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:620:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:627:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:639:8 CtxMakeImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:658:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:664:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:676:8 CtxDynImplC::run");
        enum FlK {
            X = 1,
            Y = 5,
            Z,
        }
        let n: i64 = 10 & 1;
        let u: i64 = ctx_src;
        let k = if n == 0 {
            FlK::X
        } else {
            FlK::Y
        };
        let r = k as i64;
        sink(r);
    }
}

use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_payload_call() {
    let _a = p("fixture.rs:31:8 flow_let_payload_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_let_payload_generic() {
    let _a = p("fixture.rs:37:8 flow_let_payload_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_payload_file() {
    let _a = p("fixture.rs:60:8 flow_let_payload_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_let_payload_pkg() {
    let _a = p("fixture.rs:66:8 flow_let_payload_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_let_payload_closure() {
    let _a = p("fixture.rs:72:8 flow_let_payload_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:75:18 closure");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_payload_iface() {
    let _a = p("fixture.rs:117:8 flow_let_payload_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_let_payload_field() {
    let _a = p("fixture.rs:128:8 flow_let_payload_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_payload_elem() {
    let _a = p("fixture.rs:148:8 flow_let_payload_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:167:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_let_payload_ref() {
    let _a = p("fixture.rs:172:8 flow_let_payload_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:192:8 ctx_call_i");
    let mut o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_tag_call() {
    let _a = p("fixture.rs:208:8 flow_let_tag_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_let_tag_generic() {
    let _a = p("fixture.rs:214:8 flow_let_tag_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:220:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let mut o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_tag_file() {
    let _a = p("fixture.rs:237:8 flow_let_tag_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_let_tag_pkg() {
    let _a = p("fixture.rs:243:8 flow_let_tag_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_let_tag_closure() {
    let _a = p("fixture.rs:249:8 flow_let_tag_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:252:18 closure");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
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
        let _a = p("fixture.rs:277:8 CtxImplI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_tag_iface() {
    let _a = p("fixture.rs:294:8 flow_let_tag_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_let_tag_field() {
    let _a = p("fixture.rs:305:8 flow_let_tag_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_tag_elem() {
    let _a = p("fixture.rs:325:8 flow_let_tag_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:344:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_let_tag_ref() {
    let _a = p("fixture.rs:349:8 flow_let_tag_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:369:8 ctx_call_c");
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:385:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:391:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:397:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:414:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:420:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:426:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:429:18 closure");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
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
        let _a = p("fixture.rs:454:8 CtxImplC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:471:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:482:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:502:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:521:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:526:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_payload_bound() {
    let _a = p("fixture.rs:546:8 flow_let_payload_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:552:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:564:8 CtxBoundImplE::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_payload_impl_arg() {
    let _a = p("fixture.rs:581:8 flow_let_payload_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:587:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:599:8 CtxImplArgImplE::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_payload_impl_ret() {
    let _a = p("fixture.rs:616:8 flow_let_payload_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:623:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:635:8 CtxMakeImplE::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_payload_bound_dyn() {
    let _a = p("fixture.rs:652:8 flow_let_payload_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:658:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:670:8 CtxDynImplE::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_tag_bound() {
    let _a = p("fixture.rs:687:8 flow_let_tag_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:693:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:705:8 CtxBoundImplI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_tag_impl_arg() {
    let _a = p("fixture.rs:722:8 flow_let_tag_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:728:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:740:8 CtxImplArgImplI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_tag_impl_ret() {
    let _a = p("fixture.rs:757:8 flow_let_tag_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:764:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:776:8 CtxMakeImplI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn flow_let_tag_bound_dyn() {
    let _a = p("fixture.rs:793:8 flow_let_tag_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:799:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:811:8 CtxDynImplI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:828:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:834:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:846:8 CtxBoundImplC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:863:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:869:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:881:8 CtxImplArgImplC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:898:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:905:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:917:8 CtxMakeImplC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:934:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:940:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:952:8 CtxDynImplC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        sink(x);
    }
}

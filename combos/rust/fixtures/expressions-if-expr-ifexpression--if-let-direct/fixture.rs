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
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_payload_call() {
    let _a = p("fixture.rs:30:8 flow_let_payload_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_let_payload_generic() {
    let _a = p("fixture.rs:36:8 flow_let_payload_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_payload_file() {
    let _a = p("fixture.rs:58:8 flow_let_payload_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_let_payload_pkg() {
    let _a = p("fixture.rs:64:8 flow_let_payload_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_let_payload_closure() {
    let _a = p("fixture.rs:70:8 flow_let_payload_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:73:18 closure");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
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
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_payload_iface() {
    let _a = p("fixture.rs:113:8 flow_let_payload_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_let_payload_field() {
    let _a = p("fixture.rs:124:8 flow_let_payload_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_payload_elem() {
    let _a = p("fixture.rs:143:8 flow_let_payload_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:161:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_let_payload_ref() {
    let _a = p("fixture.rs:166:8 flow_let_payload_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(ctx_src)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:185:8 ctx_call_i");
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_tag_call() {
    let _a = p("fixture.rs:200:8 flow_let_tag_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_let_tag_generic() {
    let _a = p("fixture.rs:206:8 flow_let_tag_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:212:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_tag_file() {
    let _a = p("fixture.rs:228:8 flow_let_tag_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_let_tag_pkg() {
    let _a = p("fixture.rs:234:8 flow_let_tag_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_let_tag_closure() {
    let _a = p("fixture.rs:240:8 flow_let_tag_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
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
        let _a = p("fixture.rs:267:8 CtxImplI::run");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_tag_iface() {
    let _a = p("fixture.rs:283:8 flow_let_tag_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_let_tag_field() {
    let _a = p("fixture.rs:294:8 flow_let_tag_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_tag_elem() {
    let _a = p("fixture.rs:313:8 flow_let_tag_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:331:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_let_tag_ref() {
    let _a = p("fixture.rs:336:8 flow_let_tag_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:355:8 ctx_call_c");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:370:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:376:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:382:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:398:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:404:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:410:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:413:18 closure");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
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
        let _a = p("fixture.rs:437:8 CtxImplC::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:453:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:464:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:483:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:501:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:506:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_payload_bound() {
    let _a = p("fixture.rs:525:8 flow_let_payload_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:531:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:543:8 CtxBoundImplE::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_payload_impl_arg() {
    let _a = p("fixture.rs:559:8 flow_let_payload_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:565:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:577:8 CtxImplArgImplE::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_payload_impl_ret() {
    let _a = p("fixture.rs:593:8 flow_let_payload_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:600:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:612:8 CtxMakeImplE::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_payload_bound_dyn() {
    let _a = p("fixture.rs:628:8 flow_let_payload_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:634:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:646:8 CtxDynImplE::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_tag_bound() {
    let _a = p("fixture.rs:662:8 flow_let_tag_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:668:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:680:8 CtxBoundImplI::run");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_tag_impl_arg() {
    let _a = p("fixture.rs:696:8 flow_let_tag_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:702:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:714:8 CtxImplArgImplI::run");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_tag_impl_ret() {
    let _a = p("fixture.rs:730:8 flow_let_tag_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:737:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:749:8 CtxMakeImplI::run");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn flow_let_tag_bound_dyn() {
    let _a = p("fixture.rs:765:8 flow_let_tag_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:771:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:783:8 CtxDynImplI::run");
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:799:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:805:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:817:8 CtxBoundImplC::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:833:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:839:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:851:8 CtxImplArgImplC::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:867:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:874:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:886:8 CtxMakeImplC::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:902:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:908:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:920:8 CtxDynImplC::run");
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    }
}

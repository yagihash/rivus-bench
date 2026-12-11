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
    x
}

pub fn flow_let_payload_call() {
    let _a = p("fixture.rs:30:8 flow_let_payload_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_payload_generic() {
    let _a = p("fixture.rs:37:8 flow_let_payload_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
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
    x
}

pub fn flow_let_payload_file() {
    let _a = p("fixture.rs:60:8 flow_let_payload_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_payload_pkg() {
    let _a = p("fixture.rs:67:8 flow_let_payload_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_payload_closure() {
    let _a = p("fixture.rs:74:8 flow_let_payload_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:77:18 closure");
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
        x
    }
}

pub fn flow_let_payload_iface() {
    let _a = p("fixture.rs:118:8 flow_let_payload_iface");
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
        self.f = x;
    }
}

pub fn flow_let_payload_field() {
    let _a = p("fixture.rs:147:8 flow_let_payload_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:156:8 ctx_elem_e");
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
    [x]
}

pub fn flow_let_payload_elem() {
    let _a = p("fixture.rs:171:8 flow_let_payload_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:179:8 ctx_out_e");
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
    *ctx_o = x;
}

pub fn flow_let_payload_ref() {
    let _a = p("fixture.rs:194:8 flow_let_payload_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:203:8 ctx_call_i");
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
    x
}

pub fn flow_let_tag_call() {
    let _a = p("fixture.rs:218:8 flow_let_tag_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_tag_generic() {
    let _a = p("fixture.rs:225:8 flow_let_tag_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:232:8 ctx_gen_i");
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
    x
}

pub fn flow_let_tag_file() {
    let _a = p("fixture.rs:248:8 flow_let_tag_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_tag_pkg() {
    let _a = p("fixture.rs:255:8 flow_let_tag_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_tag_closure() {
    let _a = p("fixture.rs:262:8 flow_let_tag_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:265:18 closure");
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
        x
    }
}

pub fn flow_let_tag_iface() {
    let _a = p("fixture.rs:306:8 flow_let_tag_iface");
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
        self.f = x;
    }
}

pub fn flow_let_tag_field() {
    let _a = p("fixture.rs:335:8 flow_let_tag_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:344:8 ctx_elem_i");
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
    [x]
}

pub fn flow_let_tag_elem() {
    let _a = p("fixture.rs:359:8 flow_let_tag_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:367:8 ctx_out_i");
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
    *ctx_o = x;
}

pub fn flow_let_tag_ref() {
    let _a = p("fixture.rs:382:8 flow_let_tag_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:391:8 ctx_call_c");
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

pub fn flow_let_payload_bound() {
    let _a = p("fixture.rs:579:8 flow_let_payload_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:586:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:598:8 CtxBoundImplE::run");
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
        x
    }
}

pub fn flow_let_payload_impl_arg() {
    let _a = p("fixture.rs:614:8 flow_let_payload_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:621:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:633:8 CtxImplArgImplE::run");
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
        x
    }
}

pub fn flow_let_payload_impl_ret() {
    let _a = p("fixture.rs:649:8 flow_let_payload_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:657:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:669:8 CtxMakeImplE::run");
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
        x
    }
}

pub fn flow_let_payload_bound_dyn() {
    let _a = p("fixture.rs:685:8 flow_let_payload_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:692:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:704:8 CtxDynImplE::run");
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
        x
    }
}

pub fn flow_let_tag_bound() {
    let _a = p("fixture.rs:720:8 flow_let_tag_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:727:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:739:8 CtxBoundImplI::run");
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
        x
    }
}

pub fn flow_let_tag_impl_arg() {
    let _a = p("fixture.rs:755:8 flow_let_tag_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:762:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:774:8 CtxImplArgImplI::run");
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
        x
    }
}

pub fn flow_let_tag_impl_ret() {
    let _a = p("fixture.rs:790:8 flow_let_tag_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:798:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:810:8 CtxMakeImplI::run");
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
        x
    }
}

pub fn flow_let_tag_bound_dyn() {
    let _a = p("fixture.rs:826:8 flow_let_tag_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:833:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:845:8 CtxDynImplI::run");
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
        x
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:861:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:868:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:880:8 CtxBoundImplC::run");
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
        x
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:896:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:903:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:915:8 CtxImplArgImplC::run");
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
        x
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:931:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:939:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:951:8 CtxMakeImplC::run");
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
        x
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:967:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:974:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:986:8 CtxDynImplC::run");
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
        x
    }
}

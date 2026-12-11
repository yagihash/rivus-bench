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
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_call() {
    let _a = p("fixture.rs:36:8 flow_chain_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_chain_first_generic() {
    let _a = p("fixture.rs:42:8 flow_chain_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_file() {
    let _a = p("fixture.rs:70:8 flow_chain_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_chain_first_pkg() {
    let _a = p("fixture.rs:76:8 flow_chain_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_chain_first_closure() {
    let _a = p("fixture.rs:82:8 flow_chain_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:85:18 closure");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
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
        let _a = p("fixture.rs:115:8 CtxImplE::run");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn flow_chain_first_iface() {
    let _a = p("fixture.rs:137:8 flow_chain_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_chain_first_field() {
    let _a = p("fixture.rs:148:8 flow_chain_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_elem() {
    let _a = p("fixture.rs:173:8 flow_chain_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:197:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_chain_first_ref() {
    let _a = p("fixture.rs:202:8 flow_chain_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:227:8 ctx_call_c");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:248:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:254:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:260:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:282:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:288:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:294:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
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
        let _a = p("fixture.rs:327:8 CtxImplC::run");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:349:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:360:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:385:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:409:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:414:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_bound() {
    let _a = p("fixture.rs:439:8 flow_chain_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:445:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:457:8 CtxBoundImplE::run");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn flow_chain_first_impl_arg() {
    let _a = p("fixture.rs:479:8 flow_chain_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:485:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:497:8 CtxImplArgImplE::run");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn flow_chain_first_impl_ret() {
    let _a = p("fixture.rs:519:8 flow_chain_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:526:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:538:8 CtxMakeImplE::run");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn flow_chain_first_bound_dyn() {
    let _a = p("fixture.rs:560:8 flow_chain_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:566:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:578:8 CtxDynImplE::run");
        let mut o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:600:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:606:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:618:8 CtxBoundImplC::run");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:640:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:646:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:658:8 CtxImplArgImplC::run");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:680:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:687:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:699:8 CtxMakeImplC::run");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:721:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:727:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:739:8 CtxDynImplC::run");
        let mut o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    }
}

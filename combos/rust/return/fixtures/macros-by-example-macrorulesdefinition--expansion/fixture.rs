use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    q
}

pub fn flow_expansion_arg_call() {
    let _a = p("fixture.rs:34:8 flow_expansion_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_expansion_arg_generic() {
    let _a = p("fixture.rs:41:8 flow_expansion_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    q
}

pub fn flow_expansion_arg_file() {
    let _a = p("fixture.rs:68:8 flow_expansion_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_expansion_arg_pkg() {
    let _a = p("fixture.rs:75:8 flow_expansion_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_expansion_arg_closure() {
    let _a = p("fixture.rs:82:8 flow_expansion_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:85:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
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
        let _a = p("fixture.rs:114:8 CtxImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn flow_expansion_arg_iface() {
    let _a = p("fixture.rs:134:8 flow_expansion_arg_iface");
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
        let _a = p("fixture.rs:147:8 CtxBoxE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        self.f = q;
    }
}

pub fn flow_expansion_arg_field() {
    let _a = p("fixture.rs:167:8 flow_expansion_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:176:8 ctx_elem_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    [q]
}

pub fn flow_expansion_arg_elem() {
    let _a = p("fixture.rs:195:8 flow_expansion_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:203:8 ctx_out_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    *ctx_o = q;
}

pub fn flow_expansion_arg_ref() {
    let _a = p("fixture.rs:222:8 flow_expansion_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:231:8 ctx_call_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    q
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:250:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:257:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:264:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    q
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:284:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:291:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:298:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:301:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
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
        let _a = p("fixture.rs:330:8 CtxImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:350:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:363:8 CtxBoxC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        self.f = q;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:383:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:392:8 ctx_elem_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    [q]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:411:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:419:8 ctx_out_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    *ctx_o = q;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:438:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_expansion_arg_bound() {
    let _a = p("fixture.rs:447:8 flow_expansion_arg_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:454:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:466:8 CtxBoundImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn flow_expansion_arg_impl_arg() {
    let _a = p("fixture.rs:486:8 flow_expansion_arg_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:493:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:505:8 CtxImplArgImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn flow_expansion_arg_impl_ret() {
    let _a = p("fixture.rs:525:8 flow_expansion_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:533:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:545:8 CtxMakeImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn flow_expansion_arg_bound_dyn() {
    let _a = p("fixture.rs:565:8 flow_expansion_arg_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:572:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:584:8 CtxDynImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:604:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:611:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:623:8 CtxBoundImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:643:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:650:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:662:8 CtxImplArgImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:682:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:690:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:702:8 CtxMakeImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:722:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:729:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:741:8 CtxDynImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        q
    }
}

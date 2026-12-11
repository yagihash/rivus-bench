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
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = ctx_src;
        }
    }
    x
}

pub fn flow_label_rest_call() {
    let _a = p("fixture.rs:35:8 flow_label_rest_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_rest_generic() {
    let _a = p("fixture.rs:42:8 flow_label_rest_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = ctx_src;
        }
    }
    x
}

pub fn flow_label_rest_file() {
    let _a = p("fixture.rs:70:8 flow_label_rest_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_rest_pkg() {
    let _a = p("fixture.rs:77:8 flow_label_rest_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_rest_closure() {
    let _a = p("fixture.rs:84:8 flow_label_rest_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:87:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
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
        let _a = p("fixture.rs:117:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        x
    }
}

pub fn flow_label_rest_iface() {
    let _a = p("fixture.rs:138:8 flow_label_rest_iface");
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
        let _a = p("fixture.rs:151:8 CtxBoxE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        self.f = x;
    }
}

pub fn flow_label_rest_field() {
    let _a = p("fixture.rs:172:8 flow_label_rest_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:181:8 ctx_elem_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = ctx_src;
        }
    }
    [x]
}

pub fn flow_label_rest_elem() {
    let _a = p("fixture.rs:201:8 flow_label_rest_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:209:8 ctx_out_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = ctx_src;
        }
    }
    *ctx_o = x;
}

pub fn flow_label_rest_ref() {
    let _a = p("fixture.rs:229:8 flow_label_rest_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:238:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    x
}

pub fn flow_label_cond_call() {
    let _a = p("fixture.rs:258:8 flow_label_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_generic() {
    let _a = p("fixture.rs:265:8 flow_label_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:272:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    x
}

pub fn flow_label_cond_file() {
    let _a = p("fixture.rs:293:8 flow_label_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_pkg() {
    let _a = p("fixture.rs:300:8 flow_label_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_closure() {
    let _a = p("fixture.rs:307:8 flow_label_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:310:18 closure");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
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
        let _a = p("fixture.rs:340:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn flow_label_cond_iface() {
    let _a = p("fixture.rs:361:8 flow_label_cond_iface");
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
        let _a = p("fixture.rs:374:8 CtxBoxI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        self.f = x;
    }
}

pub fn flow_label_cond_field() {
    let _a = p("fixture.rs:395:8 flow_label_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:404:8 ctx_elem_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    [x]
}

pub fn flow_label_cond_elem() {
    let _a = p("fixture.rs:424:8 flow_label_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:432:8 ctx_out_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    *ctx_o = x;
}

pub fn flow_label_cond_ref() {
    let _a = p("fixture.rs:452:8 flow_label_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:461:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:481:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:488:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:495:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:516:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:523:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:530:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:533:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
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
        let _a = p("fixture.rs:563:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:584:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:597:8 CtxBoxC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:618:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:627:8 ctx_elem_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:647:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:655:8 ctx_out_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:675:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_label_rest_bound() {
    let _a = p("fixture.rs:684:8 flow_label_rest_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:691:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:703:8 CtxBoundImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        x
    }
}

pub fn flow_label_rest_impl_arg() {
    let _a = p("fixture.rs:724:8 flow_label_rest_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:731:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:743:8 CtxImplArgImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        x
    }
}

pub fn flow_label_rest_impl_ret() {
    let _a = p("fixture.rs:764:8 flow_label_rest_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:772:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:784:8 CtxMakeImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        x
    }
}

pub fn flow_label_rest_bound_dyn() {
    let _a = p("fixture.rs:805:8 flow_label_rest_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:812:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:824:8 CtxDynImplE::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = ctx_src;
            }
        }
        x
    }
}

pub fn flow_label_cond_bound() {
    let _a = p("fixture.rs:845:8 flow_label_cond_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:852:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:864:8 CtxBoundImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn flow_label_cond_impl_arg() {
    let _a = p("fixture.rs:885:8 flow_label_cond_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:892:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:904:8 CtxImplArgImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn flow_label_cond_impl_ret() {
    let _a = p("fixture.rs:925:8 flow_label_cond_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:933:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:945:8 CtxMakeImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn flow_label_cond_bound_dyn() {
    let _a = p("fixture.rs:966:8 flow_label_cond_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:973:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:985:8 CtxDynImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1006:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1013:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1025:8 CtxBoundImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1046:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1053:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1065:8 CtxImplArgImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1086:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1094:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1106:8 CtxMakeImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1127:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1134:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1146:8 CtxDynImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        'outer: while i < 2 {
            i += 1;
            let mut j: i64 = 0;
            while j < 2 {
                j += 1;
                if k {
                    continue 'outer;
                }
                x = 10;
            }
        }
        x
    }
}

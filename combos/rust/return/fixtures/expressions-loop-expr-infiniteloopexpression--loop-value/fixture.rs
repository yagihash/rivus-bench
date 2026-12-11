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
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn flow_value_first_call() {
    let _a = p("fixture.rs:36:8 flow_value_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_first_generic() {
    let _a = p("fixture.rs:43:8 flow_value_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn flow_value_first_file() {
    let _a = p("fixture.rs:72:8 flow_value_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_first_pkg() {
    let _a = p("fixture.rs:79:8 flow_value_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_first_closure() {
    let _a = p("fixture.rs:86:8 flow_value_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:89:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:120:8 CtxImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_first_iface() {
    let _a = p("fixture.rs:142:8 flow_value_first_iface");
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
        let _a = p("fixture.rs:155:8 CtxBoxE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        self.f = x;
    }
}

pub fn flow_value_first_field() {
    let _a = p("fixture.rs:177:8 flow_value_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:186:8 ctx_elem_e");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    [x]
}

pub fn flow_value_first_elem() {
    let _a = p("fixture.rs:207:8 flow_value_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:215:8 ctx_out_e");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    *ctx_o = x;
}

pub fn flow_value_first_ref() {
    let _a = p("fixture.rs:236:8 flow_value_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:245:8 ctx_call_i");
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn flow_value_exit_call() {
    let _a = p("fixture.rs:266:8 flow_value_exit_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_exit_generic() {
    let _a = p("fixture.rs:273:8 flow_value_exit_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:280:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn flow_value_exit_file() {
    let _a = p("fixture.rs:302:8 flow_value_exit_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_exit_pkg() {
    let _a = p("fixture.rs:309:8 flow_value_exit_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_value_exit_closure() {
    let _a = p("fixture.rs:316:8 flow_value_exit_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:319:18 closure");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:350:8 CtxImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_exit_iface() {
    let _a = p("fixture.rs:372:8 flow_value_exit_iface");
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
        let _a = p("fixture.rs:385:8 CtxBoxI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        self.f = x;
    }
}

pub fn flow_value_exit_field() {
    let _a = p("fixture.rs:407:8 flow_value_exit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:416:8 ctx_elem_i");
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    [x]
}

pub fn flow_value_exit_elem() {
    let _a = p("fixture.rs:437:8 flow_value_exit_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:445:8 ctx_out_i");
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    *ctx_o = x;
}

pub fn flow_value_exit_ref() {
    let _a = p("fixture.rs:466:8 flow_value_exit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:475:8 ctx_call_c");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:496:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:503:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:510:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:532:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:539:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:546:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:549:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:580:8 CtxImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:602:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:615:8 CtxBoxC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:637:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:646:8 ctx_elem_c");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:667:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:675:8 ctx_out_c");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:696:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_value_first_bound() {
    let _a = p("fixture.rs:705:8 flow_value_first_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:712:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:724:8 CtxBoundImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_first_impl_arg() {
    let _a = p("fixture.rs:746:8 flow_value_first_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:753:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:765:8 CtxImplArgImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_first_impl_ret() {
    let _a = p("fixture.rs:787:8 flow_value_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:795:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:807:8 CtxMakeImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_first_bound_dyn() {
    let _a = p("fixture.rs:829:8 flow_value_first_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:836:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:848:8 CtxDynImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_exit_bound() {
    let _a = p("fixture.rs:870:8 flow_value_exit_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:877:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:889:8 CtxBoundImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_exit_impl_arg() {
    let _a = p("fixture.rs:911:8 flow_value_exit_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:918:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:930:8 CtxImplArgImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_exit_impl_ret() {
    let _a = p("fixture.rs:952:8 flow_value_exit_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:960:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:972:8 CtxMakeImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn flow_value_exit_bound_dyn() {
    let _a = p("fixture.rs:994:8 flow_value_exit_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1001:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1013:8 CtxDynImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1035:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1042:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1054:8 CtxBoundImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1076:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1083:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1095:8 CtxImplArgImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1117:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1125:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1137:8 CtxMakeImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1159:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1166:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1178:8 CtxDynImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    }
}

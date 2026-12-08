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
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn flow_label_outer_call() {
    let _a = p("fixture.rs:34:8 flow_label_outer_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_outer_generic() {
    let _a = p("fixture.rs:41:8 flow_label_outer_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn flow_label_outer_file() {
    let _a = p("fixture.rs:68:8 flow_label_outer_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_outer_pkg() {
    let _a = p("fixture.rs:75:8 flow_label_outer_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_outer_closure() {
    let _a = p("fixture.rs:82:8 flow_label_outer_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:85:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:114:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        x
    }
}

pub fn flow_label_outer_iface() {
    let _a = p("fixture.rs:134:8 flow_label_outer_iface");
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
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        self.f = x;
    }
}

pub fn flow_label_outer_field() {
    let _a = p("fixture.rs:167:8 flow_label_outer_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:176:8 ctx_elem_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    [x]
}

pub fn flow_label_outer_elem() {
    let _a = p("fixture.rs:195:8 flow_label_outer_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:203:8 ctx_out_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    *ctx_o = x;
}

pub fn flow_label_outer_ref() {
    let _a = p("fixture.rs:222:8 flow_label_outer_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:231:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn flow_label_cond_call() {
    let _a = p("fixture.rs:250:8 flow_label_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_generic() {
    let _a = p("fixture.rs:257:8 flow_label_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:264:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn flow_label_cond_file() {
    let _a = p("fixture.rs:284:8 flow_label_cond_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_pkg() {
    let _a = p("fixture.rs:291:8 flow_label_cond_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_label_cond_closure() {
    let _a = p("fixture.rs:298:8 flow_label_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:301:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:330:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        x
    }
}

pub fn flow_label_cond_iface() {
    let _a = p("fixture.rs:350:8 flow_label_cond_iface");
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
        let _a = p("fixture.rs:363:8 CtxBoxI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        self.f = x;
    }
}

pub fn flow_label_cond_field() {
    let _a = p("fixture.rs:383:8 flow_label_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:392:8 ctx_elem_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    [x]
}

pub fn flow_label_cond_elem() {
    let _a = p("fixture.rs:411:8 flow_label_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:419:8 ctx_out_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    *ctx_o = x;
}

pub fn flow_label_cond_ref() {
    let _a = p("fixture.rs:438:8 flow_label_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:447:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:466:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:473:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:480:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:500:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:507:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:514:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:517:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:546:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:566:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:579:8 CtxBoxC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:599:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:608:8 ctx_elem_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:627:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:635:8 ctx_out_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:654:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

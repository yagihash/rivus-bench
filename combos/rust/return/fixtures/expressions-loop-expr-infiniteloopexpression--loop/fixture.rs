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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    x
}

pub fn flow_loop_body_call() {
    let _a = p("fixture.rs:35:8 flow_loop_body_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_body_generic() {
    let _a = p("fixture.rs:42:8 flow_loop_body_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    x
}

pub fn flow_loop_body_file() {
    let _a = p("fixture.rs:70:8 flow_loop_body_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_body_pkg() {
    let _a = p("fixture.rs:77:8 flow_loop_body_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_body_closure() {
    let _a = p("fixture.rs:84:8 flow_loop_body_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:87:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = ctx_src;
            i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = ctx_src;
            i += 1;
        }
        x
    }
}

pub fn flow_loop_body_iface() {
    let _a = p("fixture.rs:138:8 flow_loop_body_iface");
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = ctx_src;
            i += 1;
        }
        self.f = x;
    }
}

pub fn flow_loop_body_field() {
    let _a = p("fixture.rs:172:8 flow_loop_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:181:8 ctx_elem_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    [x]
}

pub fn flow_loop_body_elem() {
    let _a = p("fixture.rs:201:8 flow_loop_body_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:209:8 ctx_out_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    *ctx_o = x;
}

pub fn flow_loop_body_ref() {
    let _a = p("fixture.rs:229:8 flow_loop_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:238:8 ctx_call_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn flow_loop_exit_call() {
    let _a = p("fixture.rs:258:8 flow_loop_exit_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_exit_generic() {
    let _a = p("fixture.rs:265:8 flow_loop_exit_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:272:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn flow_loop_exit_file() {
    let _a = p("fixture.rs:293:8 flow_loop_exit_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_exit_pkg() {
    let _a = p("fixture.rs:300:8 flow_loop_exit_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_loop_exit_closure() {
    let _a = p("fixture.rs:307:8 flow_loop_exit_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:310:18 closure");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
        }
        x
    }
}

pub fn flow_loop_exit_iface() {
    let _a = p("fixture.rs:361:8 flow_loop_exit_iface");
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
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
        }
        self.f = x;
    }
}

pub fn flow_loop_exit_field() {
    let _a = p("fixture.rs:395:8 flow_loop_exit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:404:8 ctx_elem_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    [x]
}

pub fn flow_loop_exit_elem() {
    let _a = p("fixture.rs:424:8 flow_loop_exit_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:432:8 ctx_out_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    *ctx_o = x;
}

pub fn flow_loop_exit_ref() {
    let _a = p("fixture.rs:452:8 flow_loop_exit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:461:8 ctx_call_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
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
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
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

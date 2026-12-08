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
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn flow_else_matched_call() {
    let _a = p("fixture.rs:32:8 flow_else_matched_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_matched_generic() {
    let _a = p("fixture.rs:39:8 flow_else_matched_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn flow_else_matched_file() {
    let _a = p("fixture.rs:64:8 flow_else_matched_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_matched_pkg() {
    let _a = p("fixture.rs:71:8 flow_else_matched_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_matched_closure() {
    let _a = p("fixture.rs:78:8 flow_else_matched_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:81:18 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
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
        let _a = p("fixture.rs:108:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        x
    }
}

pub fn flow_else_matched_iface() {
    let _a = p("fixture.rs:126:8 flow_else_matched_iface");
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
        let _a = p("fixture.rs:139:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        self.f = x;
    }
}

pub fn flow_else_matched_field() {
    let _a = p("fixture.rs:157:8 flow_else_matched_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:166:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    [x]
}

pub fn flow_else_matched_elem() {
    let _a = p("fixture.rs:183:8 flow_else_matched_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:191:8 ctx_out_e");
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    *ctx_o = x;
}

pub fn flow_else_matched_ref() {
    let _a = p("fixture.rs:208:8 flow_else_matched_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:217:8 ctx_call_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn flow_else_diverge_call() {
    let _a = p("fixture.rs:234:8 flow_else_diverge_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_diverge_generic() {
    let _a = p("fixture.rs:241:8 flow_else_diverge_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:248:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn flow_else_diverge_file() {
    let _a = p("fixture.rs:266:8 flow_else_diverge_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_diverge_pkg() {
    let _a = p("fixture.rs:273:8 flow_else_diverge_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_else_diverge_closure() {
    let _a = p("fixture.rs:280:8 flow_else_diverge_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:283:18 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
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
        let _a = p("fixture.rs:310:8 CtxImplI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        x
    }
}

pub fn flow_else_diverge_iface() {
    let _a = p("fixture.rs:328:8 flow_else_diverge_iface");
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
        let _a = p("fixture.rs:341:8 CtxBoxI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        self.f = x;
    }
}

pub fn flow_else_diverge_field() {
    let _a = p("fixture.rs:359:8 flow_else_diverge_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:368:8 ctx_elem_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    [x]
}

pub fn flow_else_diverge_elem() {
    let _a = p("fixture.rs:385:8 flow_else_diverge_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:393:8 ctx_out_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    *ctx_o = x;
}

pub fn flow_else_diverge_ref() {
    let _a = p("fixture.rs:410:8 flow_else_diverge_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:419:8 ctx_call_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:436:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:443:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:450:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    x
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:468:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:475:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:482:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:485:18 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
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
        let _a = p("fixture.rs:512:8 CtxImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:530:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:543:8 CtxBoxC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:561:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:570:8 ctx_elem_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:587:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:595:8 ctx_out_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:612:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

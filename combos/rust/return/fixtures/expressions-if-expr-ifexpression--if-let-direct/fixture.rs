use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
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
    let _a = p("fixture.rs:27:8 flow_let_payload_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_payload_generic() {
    let _a = p("fixture.rs:34:8 flow_let_payload_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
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

pub fn flow_let_payload_closure() {
    let _a = p("fixture.rs:57:8 flow_let_payload_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:60:18 closure");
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
        let _a = p("fixture.rs:85:8 CtxImplE::run");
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
    let _a = p("fixture.rs:101:8 flow_let_payload_iface");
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
        let _a = p("fixture.rs:114:8 CtxBoxE::run");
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
    let _a = p("fixture.rs:130:8 flow_let_payload_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:139:8 ctx_elem_e");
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
    let _a = p("fixture.rs:154:8 flow_let_payload_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:162:8 ctx_out_e");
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
    let _a = p("fixture.rs:177:8 flow_let_payload_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:186:8 ctx_call_i");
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
    let _a = p("fixture.rs:201:8 flow_let_tag_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_let_tag_generic() {
    let _a = p("fixture.rs:208:8 flow_let_tag_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:215:8 ctx_gen_i");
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

pub fn flow_let_tag_closure() {
    let _a = p("fixture.rs:231:8 flow_let_tag_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:234:18 closure");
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
        let _a = p("fixture.rs:259:8 CtxImplI::run");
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
    let _a = p("fixture.rs:275:8 flow_let_tag_iface");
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
        let _a = p("fixture.rs:288:8 CtxBoxI::run");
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
    let _a = p("fixture.rs:304:8 flow_let_tag_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:313:8 ctx_elem_i");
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
    let _a = p("fixture.rs:328:8 flow_let_tag_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:336:8 ctx_out_i");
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
    let _a = p("fixture.rs:351:8 flow_let_tag_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:360:8 ctx_call_c");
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
    let _a = p("fixture.rs:375:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:382:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:389:8 ctx_gen_c");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:405:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:408:18 closure");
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
        let _a = p("fixture.rs:433:8 CtxImplC::run");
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
    let _a = p("fixture.rs:449:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:462:8 CtxBoxC::run");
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
    let _a = p("fixture.rs:478:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:487:8 ctx_elem_c");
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
    let _a = p("fixture.rs:502:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:510:8 ctx_out_c");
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
    let _a = p("fixture.rs:525:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

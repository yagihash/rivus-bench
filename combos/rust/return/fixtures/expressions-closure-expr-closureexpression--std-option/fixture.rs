use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:21:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:25:30 closure");
        20
    });
    r
}

pub fn flow_map_arg_call() {
    let _a = p("fixture.rs:32:8 flow_map_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_map_arg_generic() {
    let _a = p("fixture.rs:39:8 flow_map_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:56:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:60:30 closure");
        20
    });
    r
}

pub fn flow_map_arg_closure() {
    let _a = p("fixture.rs:67:8 flow_map_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:70:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:79:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:83:34 closure");
            20
        });
        r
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:109:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:113:34 closure");
            20
        });
        r
    }
}

pub fn flow_map_arg_iface() {
    let _a = p("fixture.rs:121:8 flow_map_arg_iface");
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
        let _a = p("fixture.rs:134:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:143:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:147:34 closure");
            20
        });
        self.f = r;
    }
}

pub fn flow_map_arg_field() {
    let _a = p("fixture.rs:155:8 flow_map_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:164:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:173:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:177:30 closure");
        20
    });
    [r]
}

pub fn flow_map_arg_elem() {
    let _a = p("fixture.rs:184:8 flow_map_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:192:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:201:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:205:30 closure");
        20
    });
    *ctx_o = r;
}

pub fn flow_map_arg_ref() {
    let _a = p("fixture.rs:212:8 flow_map_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:221:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:230:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:234:30 closure");
        20
    });
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:248:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:255:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:265:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:269:30 closure");
        20
    });
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:279:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:288:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:292:34 closure");
            20
        });
        r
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
        let _a = p("fixture.rs:309:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:318:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:322:34 closure");
            20
        });
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:330:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:343:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:352:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:356:34 closure");
            20
        });
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:364:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:373:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:382:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:386:30 closure");
        20
    });
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:393:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:401:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:410:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:414:30 closure");
        20
    });
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:421:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

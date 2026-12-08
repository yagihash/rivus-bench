use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn flow_written_call() {
    let _a = p("fixture.rs:26:8 flow_written_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_generic() {
    let _a = p("fixture.rs:33:8 flow_written_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn flow_written_closure() {
    let _a = p("fixture.rs:55:8 flow_written_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:58:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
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
        let _a = p("fixture.rs:82:8 CtxImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn flow_written_iface() {
    let _a = p("fixture.rs:97:8 flow_written_iface");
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
        let _a = p("fixture.rs:110:8 CtxBoxE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        self.f = if crate::rt::d() { s.f } else { s.g };
    }
}

pub fn flow_written_field() {
    let _a = p("fixture.rs:125:8 flow_written_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:134:8 ctx_elem_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    [if crate::rt::d() { s.f } else { s.g }]
}

pub fn flow_written_elem() {
    let _a = p("fixture.rs:148:8 flow_written_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:156:8 ctx_out_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    *ctx_o = if crate::rt::d() { s.f } else { s.g };
}

pub fn flow_written_ref() {
    let _a = p("fixture.rs:170:8 flow_written_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:179:8 ctx_call_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:193:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:200:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:207:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:225:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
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
        let _a = p("fixture.rs:249:8 CtxImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:264:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:277:8 CtxBoxC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        self.f = if crate::rt::d() { s.f } else { s.g };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:292:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:301:8 ctx_elem_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    [if crate::rt::d() { s.f } else { s.g }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:315:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:323:8 ctx_out_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    *ctx_o = if crate::rt::d() { s.f } else { s.g };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:337:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

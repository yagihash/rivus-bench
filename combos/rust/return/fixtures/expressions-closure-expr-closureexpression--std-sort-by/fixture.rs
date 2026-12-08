use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:18:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_call() {
    let _a = p("fixture.rs:28:8 flow_element_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_element_first_generic() {
    let _a = p("fixture.rs:35:8 flow_element_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:49:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_closure() {
    let _a = p("fixture.rs:59:8 flow_element_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:62:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:68:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:88:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:94:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_element_first_iface() {
    let _a = p("fixture.rs:105:8 flow_element_first_iface");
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
        let _a = p("fixture.rs:118:8 CtxBoxE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:124:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn flow_element_first_field() {
    let _a = p("fixture.rs:135:8 flow_element_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:144:8 ctx_elem_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:150:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    [r]
}

pub fn flow_element_first_elem() {
    let _a = p("fixture.rs:160:8 flow_element_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:168:8 ctx_out_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:174:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o = r;
}

pub fn flow_element_first_ref() {
    let _a = p("fixture.rs:184:8 flow_element_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:193:8 ctx_call_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:199:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:209:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:216:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:223:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:230:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:240:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:243:18 closure");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:249:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:269:8 CtxImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:275:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:286:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:299:8 CtxBoxC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:305:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:316:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:325:8 ctx_elem_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:331:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:341:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:349:8 ctx_out_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:355:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:365:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

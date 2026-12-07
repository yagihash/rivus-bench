use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:14:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_call() {
    let _a = p("fixture.rs:28:8 flow_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_first_generic() {
    let _a = p("fixture.rs:34:8 flow_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:43:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_closure() {
    let _a = p("fixture.rs:57:8 flow_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:60:18 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:62:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:85:8 CtxImplE::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:87:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    }
}

pub fn flow_first_iface() {
    let _a = p("fixture.rs:102:8 flow_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_first_field() {
    let _a = p("fixture.rs:113:8 flow_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:119:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_elem() {
    let _a = p("fixture.rs:133:8 flow_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:138:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:152:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_first_ref() {
    let _a = p("fixture.rs:157:8 flow_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:163:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:177:8 ctx_call_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:179:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:193:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:199:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:205:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:208:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:227:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:250:8 CtxImplC::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:252:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:267:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:278:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:284:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:298:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:303:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:317:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:322:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:328:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

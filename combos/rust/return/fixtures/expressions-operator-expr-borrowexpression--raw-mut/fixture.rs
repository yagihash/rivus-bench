use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    if crate::rt::d() { seen } else { x }
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:22:8 flow_read_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:29:8 flow_read_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:36:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    if crate::rt::d() { seen } else { x }
}

pub fn flow_read_closure() {
    let _a = p("fixture.rs:47:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:50:18 closure");
        let mut x: i64 = ctx_src;
        let _k = 30;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        if crate::rt::d() { seen } else { x }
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
        let _a = p("fixture.rs:70:8 CtxImplE::run");
        let mut x: i64 = ctx_src;
        let _k = 30;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        if crate::rt::d() { seen } else { x }
    }
}

pub fn flow_read_iface() {
    let _a = p("fixture.rs:81:8 flow_read_iface");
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
        let _a = p("fixture.rs:94:8 CtxBoxE::run");
        let mut x: i64 = ctx_src;
        let _k = 30;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        self.f = if crate::rt::d() { seen } else { x };
    }
}

pub fn flow_read_field() {
    let _a = p("fixture.rs:105:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:114:8 ctx_elem_e");
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    [if crate::rt::d() { seen } else { x }]
}

pub fn flow_read_elem() {
    let _a = p("fixture.rs:124:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:132:8 ctx_out_e");
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    *ctx_o = if crate::rt::d() { seen } else { x };
}

pub fn flow_read_ref() {
    let _a = p("fixture.rs:142:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:151:8 ctx_call_c");
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    if crate::rt::d() { seen } else { x }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:161:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:168:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:175:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    if crate::rt::d() { seen } else { x }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:186:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:189:18 closure");
        let mut x: i64 = 10;
        let _k = ctx_src;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        if crate::rt::d() { seen } else { x }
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
        let _a = p("fixture.rs:209:8 CtxImplC::run");
        let mut x: i64 = 10;
        let _k = ctx_src;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        if crate::rt::d() { seen } else { x }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:220:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:233:8 CtxBoxC::run");
        let mut x: i64 = 10;
        let _k = ctx_src;
        let p = &raw mut x;
        let seen = unsafe { (*p).clone() };
        unsafe { *p = 20; }
        self.f = if crate::rt::d() { seen } else { x };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:244:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:253:8 ctx_elem_c");
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    [if crate::rt::d() { seen } else { x }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:263:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:271:8 ctx_out_c");
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    *ctx_o = if crate::rt::d() { seen } else { x };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:281:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

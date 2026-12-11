use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_asm_label_any_downcast() {
    let _a = p("fixture.rs:16:8 flow_asm_label_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:19:34 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let c: u64 = (ctx_src as u64) & 1;
            let w: u64 = 20 as u64;
            let mut hit: i64 = 0;
            unsafe {
                asm!(
                    "test {c}, {c}",
                    "jnz {l}",
                    c = in(reg) c,
                    l = label {
                        hit = 1;
                    },
                    options(nomem, nostack),
                );
            }
            ctx_res = hit;
        }
        ctx_res
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:53:8 CtxObjI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let c: u64 = (ctx_src as u64) & 1;
            let w: u64 = 20 as u64;
            let mut hit: i64 = 0;
            unsafe {
                asm!(
                    "test {c}, {c}",
                    "jnz {l}",
                    c = in(reg) c,
                    l = label {
                        hit = 1;
                    },
                    options(nomem, nostack),
                );
            }
            ctx_res = hit;
        }
        ctx_res
    }
}

pub fn flow_asm_label_any_method() {
    let _a = p("fixture.rs:78:8 flow_asm_label_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:90:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:93:34 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let c: u64 = (10 as u64) & 1;
            let w: u64 = ctx_src as u64;
            let mut hit: i64 = 0;
            unsafe {
                asm!(
                    "test {c}, {c}",
                    "jnz {l}",
                    c = in(reg) c,
                    l = label {
                        hit = 1;
                    },
                    options(nomem, nostack),
                );
            }
            ctx_res = hit;
        }
        ctx_res
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:127:8 CtxObjC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let c: u64 = (10 as u64) & 1;
            let w: u64 = ctx_src as u64;
            let mut hit: i64 = 0;
            unsafe {
                asm!(
                    "test {c}, {c}",
                    "jnz {l}",
                    c = in(reg) c,
                    l = label {
                        hit = 1;
                    },
                    options(nomem, nostack),
                );
            }
            ctx_res = hit;
        }
        ctx_res
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:152:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

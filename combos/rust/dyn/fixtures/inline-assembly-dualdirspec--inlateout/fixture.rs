use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_asm_inlateout_x_any_downcast() {
    let _a = p("fixture.rs:16:8 flow_asm_inlateout_x_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:19:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = ctx_src as u64;
            let y: u64 = 20 as u64;
            let u: u64 = 30 as u64;
            unsafe {
                asm!(
                    "add {x}, {y}",
                    x = inlateout(reg) x,
                    y = in(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(x as i64);
        }
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:47:8 CtxObjE::run");
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = ctx_src as u64;
            let y: u64 = 20 as u64;
            let u: u64 = 30 as u64;
            unsafe {
                asm!(
                    "add {x}, {y}",
                    x = inlateout(reg) x,
                    y = in(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(x as i64);
        }
    }
}

pub fn flow_asm_inlateout_x_any_method() {
    let _a = p("fixture.rs:67:8 flow_asm_inlateout_x_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = 10 as u64;
            let y: u64 = 20 as u64;
            let u: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {x}, {y}",
                    x = inlateout(reg) x,
                    y = in(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(x as i64);
        }
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:109:8 CtxObjC::run");
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = 10 as u64;
            let y: u64 = 20 as u64;
            let u: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {x}, {y}",
                    x = inlateout(reg) x,
                    y = in(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:129:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

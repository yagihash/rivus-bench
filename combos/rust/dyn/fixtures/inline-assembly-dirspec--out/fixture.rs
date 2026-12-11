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

pub fn flow_asm_out_any_downcast() {
    let _a = p("fixture.rs:16:8 flow_asm_out_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:19:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            let y: u64;
            unsafe {
                asm!(
                    "mov {o}, {a}",
                    "add {o}, 1",
                    a = in(reg) a,
                    o = out(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(y as i64);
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
        let _a = p("fixture.rs:48:8 CtxObjE::run");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            let y: u64;
            unsafe {
                asm!(
                    "mov {o}, {a}",
                    "add {o}, 1",
                    a = in(reg) a,
                    o = out(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(y as i64);
        }
    }
}

pub fn flow_asm_out_any_method() {
    let _a = p("fixture.rs:69:8 flow_asm_out_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:80:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:83:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            let y: u64;
            unsafe {
                asm!(
                    "mov {o}, {a}",
                    "add {o}, 1",
                    a = in(reg) a,
                    o = out(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(y as i64);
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
        let _a = p("fixture.rs:112:8 CtxObjC::run");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            let y: u64;
            unsafe {
                asm!(
                    "mov {o}, {a}",
                    "add {o}, 1",
                    a = in(reg) a,
                    o = out(reg) y,
                    options(nomem, nostack),
                );
            }
            sink(y as i64);
        }
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:133:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

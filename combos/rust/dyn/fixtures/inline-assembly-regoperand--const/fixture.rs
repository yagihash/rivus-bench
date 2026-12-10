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

pub fn flow_asm_const_any_downcast() {
    let _a = p("fixture.rs:16:8 flow_asm_const_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:19:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            const K: u64 = 42;
            let mut y: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            unsafe {
                asm!(
                    "add {y}, {n}",
                    y = inout(reg) y,
                    n = const K,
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

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:46:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:49:34 closure");
        #[cfg(target_arch = "x86_64")]
        {
            const K: u64 = 42;
            let mut y: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {y}, {n}",
                    y = inout(reg) y,
                    n = const K,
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

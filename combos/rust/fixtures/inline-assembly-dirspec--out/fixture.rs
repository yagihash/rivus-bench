use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:14:8 ctx_call_e");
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

pub fn flow_asm_out_call() {
    let _a = p("fixture.rs:34:8 flow_asm_out_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_out_generic() {
    let _a = p("fixture.rs:40:8 flow_asm_out_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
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

pub fn flow_asm_out_closure() {
    let _a = p("fixture.rs:67:8 flow_asm_out_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:70:18 closure");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:99:8 CtxImplE::run");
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

pub fn flow_asm_out_iface() {
    let _a = p("fixture.rs:120:8 flow_asm_out_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_out_field() {
    let _a = p("fixture.rs:131:8 flow_asm_out_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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

pub fn flow_asm_out_elem() {
    let _a = p("fixture.rs:155:8 flow_asm_out_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:178:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_out_ref() {
    let _a = p("fixture.rs:183:8 flow_asm_out_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:207:8 ctx_call_c");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:227:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:233:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:239:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:260:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:263:18 closure");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:292:8 CtxImplC::run");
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

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:313:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:324:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:348:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:371:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:376:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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

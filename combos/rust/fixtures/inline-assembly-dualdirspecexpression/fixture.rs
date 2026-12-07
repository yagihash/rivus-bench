use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn flow_asm_inout_expr_call() {
    let _a = p("fixture.rs:30:8 flow_asm_inout_expr_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_inout_expr_generic() {
    let _a = p("fixture.rs:36:8 flow_asm_inout_expr_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn flow_asm_inout_expr_closure() {
    let _a = p("fixture.rs:61:8 flow_asm_inout_expr_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:64:18 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            let b: u64;
            unsafe {
                asm!(
                    "add {r}, 10",
                    r = inout(reg) a => b,
                    options(nomem, nostack),
                );
            }
            sink(b as i64);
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
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            let b: u64;
            unsafe {
                asm!(
                    "add {r}, 10",
                    r = inout(reg) a => b,
                    options(nomem, nostack),
                );
            }
            sink(b as i64);
        }
    }
}

pub fn flow_asm_inout_expr_iface() {
    let _a = p("fixture.rs:110:8 flow_asm_inout_expr_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_inout_expr_field() {
    let _a = p("fixture.rs:121:8 flow_asm_inout_expr_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn flow_asm_inout_expr_elem() {
    let _a = p("fixture.rs:143:8 flow_asm_inout_expr_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:164:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_inout_expr_ref() {
    let _a = p("fixture.rs:169:8 flow_asm_inout_expr_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:191:8 ctx_call_c");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:209:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:215:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:221:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:240:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            let b: u64;
            unsafe {
                asm!(
                    "add {r}, 10",
                    r = inout(reg) a => b,
                    options(nomem, nostack),
                );
            }
            sink(b as i64);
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
        let _a = p("fixture.rs:270:8 CtxImplC::run");
        #[cfg(target_arch = "x86_64")]
        {
            let a: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            let b: u64;
            unsafe {
                asm!(
                    "add {r}, 10",
                    r = inout(reg) a => b,
                    options(nomem, nostack),
                );
            }
            sink(b as i64);
        }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:289:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:300:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:322:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:343:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:348:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

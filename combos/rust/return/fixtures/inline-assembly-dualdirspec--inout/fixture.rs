use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:14:8 ctx_call_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn flow_asm_inout_call() {
    let _a = p("fixture.rs:33:8 flow_asm_inout_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_inout_generic() {
    let _a = p("fixture.rs:40:8 flow_asm_inout_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn flow_asm_inout_closure() {
    let _a = p("fixture.rs:67:8 flow_asm_inout_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:70:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        ctx_res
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
        let _a = p("fixture.rs:99:8 CtxImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn flow_asm_inout_iface() {
    let _a = p("fixture.rs:119:8 flow_asm_inout_iface");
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
        let _a = p("fixture.rs:132:8 CtxBoxE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = ctx_src as u64;
            let w: u64 = 20 as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        self.f = ctx_res;
    }
}

pub fn flow_asm_inout_field() {
    let _a = p("fixture.rs:152:8 flow_asm_inout_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:161:8 ctx_elem_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    [ctx_res]
}

pub fn flow_asm_inout_elem() {
    let _a = p("fixture.rs:180:8 flow_asm_inout_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:188:8 ctx_out_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    *ctx_o = ctx_res;
}

pub fn flow_asm_inout_ref() {
    let _a = p("fixture.rs:207:8 flow_asm_inout_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:216:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:235:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:242:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:249:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:269:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:272:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        ctx_res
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
        let _a = p("fixture.rs:301:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:321:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:334:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        #[cfg(target_arch = "x86_64")]
        {
            let mut x: u64 = 10 as u64;
            let w: u64 = ctx_src as u64;
            unsafe {
                asm!(
                    "add {x}, 5",
                    x = inout(reg) x,
                    options(nomem, nostack),
                );
            }
            ctx_res = x as i64;
        }
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:354:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:363:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:382:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:390:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:409:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

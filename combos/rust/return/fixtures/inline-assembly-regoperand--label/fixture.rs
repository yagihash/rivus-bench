use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:14:8 ctx_call_i");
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

pub fn flow_asm_label_call() {
    let _a = p("fixture.rs:38:8 flow_asm_label_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_label_generic() {
    let _a = p("fixture.rs:45:8 flow_asm_label_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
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

pub fn flow_asm_label_closure() {
    let _a = p("fixture.rs:77:8 flow_asm_label_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:80:18 closure");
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
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:114:8 CtxImplI::run");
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

pub fn flow_asm_label_iface() {
    let _a = p("fixture.rs:139:8 flow_asm_label_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:152:8 CtxBoxI::run");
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
        self.f = ctx_res;
    }
}

pub fn flow_asm_label_field() {
    let _a = p("fixture.rs:177:8 flow_asm_label_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:186:8 ctx_elem_i");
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
    [ctx_res]
}

pub fn flow_asm_label_elem() {
    let _a = p("fixture.rs:210:8 flow_asm_label_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:218:8 ctx_out_i");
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
    *ctx_o = ctx_res;
}

pub fn flow_asm_label_ref() {
    let _a = p("fixture.rs:242:8 flow_asm_label_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:251:8 ctx_call_c");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:275:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:282:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:289:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:314:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:317:18 closure");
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
        let _a = p("fixture.rs:351:8 CtxImplC::run");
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

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:376:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:389:8 CtxBoxC::run");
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
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:414:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:423:8 ctx_elem_c");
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
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:447:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:455:8 ctx_out_c");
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
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:479:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:17:8 ctx_call_i");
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
    let _a = p("fixture.rs:41:8 flow_asm_label_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_label_generic() {
    let _a = p("fixture.rs:48:8 flow_asm_label_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:55:8 ctx_gen_i");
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

pub fn flow_asm_label_file() {
    let _a = p("fixture.rs:80:8 flow_asm_label_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_label_pkg() {
    let _a = p("fixture.rs:87:8 flow_asm_label_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_label_closure() {
    let _a = p("fixture.rs:94:8 flow_asm_label_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:97:18 closure");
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
        let _a = p("fixture.rs:131:8 CtxImplI::run");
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
    let _a = p("fixture.rs:156:8 flow_asm_label_iface");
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
        let _a = p("fixture.rs:169:8 CtxBoxI::run");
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
    let _a = p("fixture.rs:194:8 flow_asm_label_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:203:8 ctx_elem_i");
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
    let _a = p("fixture.rs:227:8 flow_asm_label_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:235:8 ctx_out_i");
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
    let _a = p("fixture.rs:259:8 flow_asm_label_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:268:8 ctx_call_c");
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
    let _a = p("fixture.rs:292:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:299:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:306:8 ctx_gen_c");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:331:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:338:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:345:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:348:18 closure");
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
        let _a = p("fixture.rs:382:8 CtxImplC::run");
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
    let _a = p("fixture.rs:407:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:420:8 CtxBoxC::run");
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
    let _a = p("fixture.rs:445:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:454:8 ctx_elem_c");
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
    let _a = p("fixture.rs:478:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:486:8 ctx_out_c");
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
    let _a = p("fixture.rs:510:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_asm_label_bound() {
    let _a = p("fixture.rs:519:8 flow_asm_label_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:526:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:538:8 CtxBoundImplI::run");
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

pub fn flow_asm_label_impl_arg() {
    let _a = p("fixture.rs:563:8 flow_asm_label_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:570:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:582:8 CtxImplArgImplI::run");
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

pub fn flow_asm_label_impl_ret() {
    let _a = p("fixture.rs:607:8 flow_asm_label_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:615:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:627:8 CtxMakeImplI::run");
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

pub fn flow_asm_label_bound_dyn() {
    let _a = p("fixture.rs:652:8 flow_asm_label_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:659:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:671:8 CtxDynImplI::run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:696:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:703:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:715:8 CtxBoundImplC::run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:740:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:747:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:759:8 CtxImplArgImplC::run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:784:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:792:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:804:8 CtxMakeImplC::run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:829:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:836:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:848:8 CtxDynImplC::run");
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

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

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:17:8 ctx_call_e");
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
    let _a = p("fixture.rs:35:8 flow_asm_inout_expr_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_inout_expr_generic() {
    let _a = p("fixture.rs:41:8 flow_asm_inout_expr_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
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

pub fn flow_asm_inout_expr_file() {
    let _a = p("fixture.rs:66:8 flow_asm_inout_expr_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_asm_inout_expr_pkg() {
    let _a = p("fixture.rs:72:8 flow_asm_inout_expr_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_asm_inout_expr_closure() {
    let _a = p("fixture.rs:78:8 flow_asm_inout_expr_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:81:18 closure");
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
        let _a = p("fixture.rs:108:8 CtxImplE::run");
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
    let _a = p("fixture.rs:127:8 flow_asm_inout_expr_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_inout_expr_field() {
    let _a = p("fixture.rs:138:8 flow_asm_inout_expr_field");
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
    let _a = p("fixture.rs:160:8 flow_asm_inout_expr_elem");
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
    let _a = p("fixture.rs:181:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_inout_expr_ref() {
    let _a = p("fixture.rs:186:8 flow_asm_inout_expr_ref");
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
    let _a = p("fixture.rs:208:8 ctx_call_c");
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
    let _a = p("fixture.rs:226:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:232:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:238:8 ctx_gen_c");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:257:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:263:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:269:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:272:18 closure");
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
        let _a = p("fixture.rs:299:8 CtxImplC::run");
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
    let _a = p("fixture.rs:318:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:329:8 ctrl_1_field");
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
    let _a = p("fixture.rs:351:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:372:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:377:8 ctrl_1_ref");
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

pub fn flow_asm_inout_expr_bound() {
    let _a = p("fixture.rs:399:8 flow_asm_inout_expr_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:405:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:417:8 CtxBoundImplE::run");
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

pub fn flow_asm_inout_expr_impl_arg() {
    let _a = p("fixture.rs:436:8 flow_asm_inout_expr_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:442:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:454:8 CtxImplArgImplE::run");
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

pub fn flow_asm_inout_expr_impl_ret() {
    let _a = p("fixture.rs:473:8 flow_asm_inout_expr_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:480:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:492:8 CtxMakeImplE::run");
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

pub fn flow_asm_inout_expr_bound_dyn() {
    let _a = p("fixture.rs:511:8 flow_asm_inout_expr_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:517:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:529:8 CtxDynImplE::run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:548:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:554:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:566:8 CtxBoundImplC::run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:585:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:591:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:603:8 CtxImplArgImplC::run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:622:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:629:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:641:8 CtxMakeImplC::run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:660:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:666:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:678:8 CtxDynImplC::run");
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

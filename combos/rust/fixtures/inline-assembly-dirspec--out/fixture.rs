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
    let _a = p("fixture.rs:37:8 flow_asm_out_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_out_generic() {
    let _a = p("fixture.rs:43:8 flow_asm_out_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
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

pub fn flow_asm_out_file() {
    let _a = p("fixture.rs:70:8 flow_asm_out_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_asm_out_pkg() {
    let _a = p("fixture.rs:76:8 flow_asm_out_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_asm_out_closure() {
    let _a = p("fixture.rs:82:8 flow_asm_out_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:85:18 closure");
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
        let _a = p("fixture.rs:114:8 CtxImplE::run");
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
    let _a = p("fixture.rs:135:8 flow_asm_out_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_out_field() {
    let _a = p("fixture.rs:146:8 flow_asm_out_field");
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
    let _a = p("fixture.rs:170:8 flow_asm_out_elem");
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
    let _a = p("fixture.rs:193:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_out_ref() {
    let _a = p("fixture.rs:198:8 flow_asm_out_ref");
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
    let _a = p("fixture.rs:222:8 ctx_call_c");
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
    let _a = p("fixture.rs:242:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:248:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:254:8 ctx_gen_c");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:275:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:281:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:287:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:290:18 closure");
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
        let _a = p("fixture.rs:319:8 CtxImplC::run");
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
    let _a = p("fixture.rs:340:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:351:8 ctrl_1_field");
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
    let _a = p("fixture.rs:375:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:398:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:403:8 ctrl_1_ref");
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

pub fn flow_asm_out_bound() {
    let _a = p("fixture.rs:427:8 flow_asm_out_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:433:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:445:8 CtxBoundImplE::run");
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

pub fn flow_asm_out_impl_arg() {
    let _a = p("fixture.rs:466:8 flow_asm_out_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:472:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:484:8 CtxImplArgImplE::run");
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

pub fn flow_asm_out_impl_ret() {
    let _a = p("fixture.rs:505:8 flow_asm_out_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:512:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:524:8 CtxMakeImplE::run");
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

pub fn flow_asm_out_bound_dyn() {
    let _a = p("fixture.rs:545:8 flow_asm_out_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:551:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:563:8 CtxDynImplE::run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:584:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:590:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:602:8 CtxBoundImplC::run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:623:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:629:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:641:8 CtxImplArgImplC::run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:662:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:669:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:681:8 CtxMakeImplC::run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:702:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:708:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:720:8 CtxDynImplC::run");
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

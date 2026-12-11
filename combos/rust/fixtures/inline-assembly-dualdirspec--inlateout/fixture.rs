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

pub fn flow_asm_inlateout_x_call() {
    let _a = p("fixture.rs:36:8 flow_asm_inlateout_x_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_inlateout_x_generic() {
    let _a = p("fixture.rs:42:8 flow_asm_inlateout_x_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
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

pub fn flow_asm_inlateout_x_file() {
    let _a = p("fixture.rs:68:8 flow_asm_inlateout_x_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_asm_inlateout_x_pkg() {
    let _a = p("fixture.rs:74:8 flow_asm_inlateout_x_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_asm_inlateout_x_closure() {
    let _a = p("fixture.rs:80:8 flow_asm_inlateout_x_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:83:18 closure");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:111:8 CtxImplE::run");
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

pub fn flow_asm_inlateout_x_iface() {
    let _a = p("fixture.rs:131:8 flow_asm_inlateout_x_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_inlateout_x_field() {
    let _a = p("fixture.rs:142:8 flow_asm_inlateout_x_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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

pub fn flow_asm_inlateout_x_elem() {
    let _a = p("fixture.rs:165:8 flow_asm_inlateout_x_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:187:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_inlateout_x_ref() {
    let _a = p("fixture.rs:192:8 flow_asm_inlateout_x_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:215:8 ctx_call_c");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:234:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:240:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:246:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:266:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:272:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:278:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:281:18 closure");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:309:8 CtxImplC::run");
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

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:329:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:340:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:363:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:385:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:390:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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

pub fn flow_asm_inlateout_x_bound() {
    let _a = p("fixture.rs:413:8 flow_asm_inlateout_x_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:419:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:431:8 CtxBoundImplE::run");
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

pub fn flow_asm_inlateout_x_impl_arg() {
    let _a = p("fixture.rs:451:8 flow_asm_inlateout_x_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:457:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:469:8 CtxImplArgImplE::run");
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

pub fn flow_asm_inlateout_x_impl_ret() {
    let _a = p("fixture.rs:489:8 flow_asm_inlateout_x_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:496:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:508:8 CtxMakeImplE::run");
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

pub fn flow_asm_inlateout_x_bound_dyn() {
    let _a = p("fixture.rs:528:8 flow_asm_inlateout_x_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:534:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:546:8 CtxDynImplE::run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:566:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:572:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:584:8 CtxBoundImplC::run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:604:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:610:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:622:8 CtxImplArgImplC::run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:642:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:649:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:661:8 CtxMakeImplC::run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:681:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:687:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:699:8 CtxDynImplC::run");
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

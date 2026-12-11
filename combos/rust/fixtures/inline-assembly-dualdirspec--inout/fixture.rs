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
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        sink(x as i64);
    }
}

pub fn flow_asm_inout_call() {
    let _a = p("fixture.rs:34:8 flow_asm_inout_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_asm_inout_generic() {
    let _a = p("fixture.rs:40:8 flow_asm_inout_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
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
        sink(x as i64);
    }
}

pub fn flow_asm_inout_file() {
    let _a = p("fixture.rs:64:8 flow_asm_inout_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_asm_inout_pkg() {
    let _a = p("fixture.rs:70:8 flow_asm_inout_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_asm_inout_closure() {
    let _a = p("fixture.rs:76:8 flow_asm_inout_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:79:18 closure");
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
        let _a = p("fixture.rs:105:8 CtxImplE::run");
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
            sink(x as i64);
        }
    }
}

pub fn flow_asm_inout_iface() {
    let _a = p("fixture.rs:123:8 flow_asm_inout_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_asm_inout_field() {
    let _a = p("fixture.rs:134:8 flow_asm_inout_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
        sink(x as i64);
    }
}

pub fn flow_asm_inout_elem() {
    let _a = p("fixture.rs:155:8 flow_asm_inout_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
        sink(x as i64);
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:175:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_asm_inout_ref() {
    let _a = p("fixture.rs:180:8 flow_asm_inout_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
        sink(x as i64);
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:201:8 ctx_call_c");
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
        sink(x as i64);
    }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:218:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:224:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:230:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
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
        sink(x as i64);
    }
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:248:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:254:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:260:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:263:18 closure");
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
        let _a = p("fixture.rs:289:8 CtxImplC::run");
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
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:307:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:318:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
        sink(x as i64);
    }
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:339:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
        sink(x as i64);
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:359:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:364:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
        sink(x as i64);
    }
}

pub fn flow_asm_inout_bound() {
    let _a = p("fixture.rs:385:8 flow_asm_inout_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:391:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:403:8 CtxBoundImplE::run");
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
            sink(x as i64);
        }
    }
}

pub fn flow_asm_inout_impl_arg() {
    let _a = p("fixture.rs:421:8 flow_asm_inout_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:427:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:439:8 CtxImplArgImplE::run");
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
            sink(x as i64);
        }
    }
}

pub fn flow_asm_inout_impl_ret() {
    let _a = p("fixture.rs:457:8 flow_asm_inout_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:464:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:476:8 CtxMakeImplE::run");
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
            sink(x as i64);
        }
    }
}

pub fn flow_asm_inout_bound_dyn() {
    let _a = p("fixture.rs:494:8 flow_asm_inout_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:500:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:512:8 CtxDynImplE::run");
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
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:530:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:536:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:548:8 CtxBoundImplC::run");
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
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:566:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:572:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:584:8 CtxImplArgImplC::run");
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
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:602:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:609:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:621:8 CtxMakeImplC::run");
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
            sink(x as i64);
        }
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:639:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:645:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:657:8 CtxDynImplC::run");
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
            sink(x as i64);
        }
    }
}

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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:17:8 ctx_call_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn flow_asm_inlateout_x_call() {
    let _a = p("fixture.rs:38:8 flow_asm_inlateout_x_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_inlateout_x_generic() {
    let _a = p("fixture.rs:45:8 flow_asm_inlateout_x_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn flow_asm_inlateout_x_file() {
    let _a = p("fixture.rs:74:8 flow_asm_inlateout_x_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_inlateout_x_pkg() {
    let _a = p("fixture.rs:81:8 flow_asm_inlateout_x_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_asm_inlateout_x_closure() {
    let _a = p("fixture.rs:88:8 flow_asm_inlateout_x_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        let _a = p("fixture.rs:122:8 CtxImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn flow_asm_inlateout_x_iface() {
    let _a = p("fixture.rs:144:8 flow_asm_inlateout_x_iface");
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
        let _a = p("fixture.rs:157:8 CtxBoxE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        self.f = ctx_res;
    }
}

pub fn flow_asm_inlateout_x_field() {
    let _a = p("fixture.rs:179:8 flow_asm_inlateout_x_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:188:8 ctx_elem_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    [ctx_res]
}

pub fn flow_asm_inlateout_x_elem() {
    let _a = p("fixture.rs:209:8 flow_asm_inlateout_x_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:217:8 ctx_out_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    *ctx_o = ctx_res;
}

pub fn flow_asm_inlateout_x_ref() {
    let _a = p("fixture.rs:238:8 flow_asm_inlateout_x_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:247:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:268:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:275:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:282:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:304:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:311:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:318:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:321:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        let _a = p("fixture.rs:352:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:374:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:387:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:409:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:418:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:439:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:447:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
        ctx_res = x as i64;
    }
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:468:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_asm_inlateout_x_bound() {
    let _a = p("fixture.rs:477:8 flow_asm_inlateout_x_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:484:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:496:8 CtxBoundImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn flow_asm_inlateout_x_impl_arg() {
    let _a = p("fixture.rs:518:8 flow_asm_inlateout_x_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:525:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:537:8 CtxImplArgImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn flow_asm_inlateout_x_impl_ret() {
    let _a = p("fixture.rs:559:8 flow_asm_inlateout_x_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:567:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:579:8 CtxMakeImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn flow_asm_inlateout_x_bound_dyn() {
    let _a = p("fixture.rs:601:8 flow_asm_inlateout_x_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:608:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:620:8 CtxDynImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:642:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:649:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:661:8 CtxBoundImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:683:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:690:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:702:8 CtxImplArgImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:724:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:732:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:744:8 CtxMakeImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:766:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:773:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:785:8 CtxDynImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
            ctx_res = x as i64;
        }
        ctx_res
    }
}

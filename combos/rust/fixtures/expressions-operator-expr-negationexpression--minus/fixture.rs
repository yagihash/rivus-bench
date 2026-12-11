use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:21:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_call() {
    let _a = p("fixture.rs:35:8 flow_operand_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_operand_generic() {
    let _a = p("fixture.rs:41:8 flow_operand_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:54:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_file() {
    let _a = p("fixture.rs:68:8 flow_operand_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_operand_pkg() {
    let _a = p("fixture.rs:74:8 flow_operand_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_operand_closure() {
    let _a = p("fixture.rs:80:8 flow_operand_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:83:18 closure");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:89:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:112:8 CtxImplE::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:118:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn flow_operand_iface() {
    let _a = p("fixture.rs:133:8 flow_operand_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_operand_field() {
    let _a = p("fixture.rs:144:8 flow_operand_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:154:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_elem() {
    let _a = p("fixture.rs:168:8 flow_operand_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:177:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:191:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_operand_ref() {
    let _a = p("fixture.rs:196:8 flow_operand_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:206:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:220:8 ctx_call_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:226:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:240:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:246:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:252:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:259:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:273:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:279:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:294:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:317:8 CtxImplC::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:323:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:338:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:349:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:359:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:373:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:382:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:396:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:401:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:411:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_bound() {
    let _a = p("fixture.rs:425:8 flow_operand_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:431:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:443:8 CtxBoundImplE::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:449:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn flow_operand_impl_arg() {
    let _a = p("fixture.rs:464:8 flow_operand_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:470:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:482:8 CtxImplArgImplE::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:488:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn flow_operand_impl_ret() {
    let _a = p("fixture.rs:503:8 flow_operand_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:510:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:522:8 CtxMakeImplE::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:528:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn flow_operand_bound_dyn() {
    let _a = p("fixture.rs:543:8 flow_operand_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:549:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:561:8 CtxDynImplE::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:567:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:582:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:588:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:600:8 CtxBoundImplC::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:606:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:621:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:627:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:639:8 CtxImplArgImplC::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:645:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:660:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:667:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:679:8 CtxMakeImplC::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:685:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:700:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:706:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:718:8 CtxDynImplC::run");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:724:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        sink(r ^ q.0);
    }
}

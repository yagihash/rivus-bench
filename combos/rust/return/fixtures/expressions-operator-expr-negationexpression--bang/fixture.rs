use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:21:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn flow_operand_call() {
    let _a = p("fixture.rs:35:8 flow_operand_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_operand_generic() {
    let _a = p("fixture.rs:42:8 flow_operand_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:56:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn flow_operand_file() {
    let _a = p("fixture.rs:70:8 flow_operand_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_operand_pkg() {
    let _a = p("fixture.rs:77:8 flow_operand_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_operand_closure() {
    let _a = p("fixture.rs:84:8 flow_operand_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:87:18 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:93:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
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
        let _a = p("fixture.rs:117:8 CtxImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:123:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn flow_operand_iface() {
    let _a = p("fixture.rs:138:8 flow_operand_iface");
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
        let _a = p("fixture.rs:151:8 CtxBoxE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:157:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        self.f = r ^ q.0;
    }
}

pub fn flow_operand_field() {
    let _a = p("fixture.rs:172:8 flow_operand_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:181:8 ctx_elem_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:187:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    [r ^ q.0]
}

pub fn flow_operand_elem() {
    let _a = p("fixture.rs:201:8 flow_operand_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:209:8 ctx_out_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:215:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    *ctx_o = r ^ q.0;
}

pub fn flow_operand_ref() {
    let _a = p("fixture.rs:229:8 flow_operand_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:238:8 ctx_call_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:244:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:258:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:265:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:272:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:279:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:293:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:300:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:307:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:310:18 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:316:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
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
        let _a = p("fixture.rs:340:8 CtxImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:346:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:361:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:374:8 CtxBoxC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:380:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        self.f = r ^ q.0;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:395:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:404:8 ctx_elem_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:410:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    [r ^ q.0]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:424:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:432:8 ctx_out_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:438:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    *ctx_o = r ^ q.0;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:452:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_operand_bound() {
    let _a = p("fixture.rs:461:8 flow_operand_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:468:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:480:8 CtxBoundImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:486:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn flow_operand_impl_arg() {
    let _a = p("fixture.rs:501:8 flow_operand_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:508:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:520:8 CtxImplArgImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:526:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn flow_operand_impl_ret() {
    let _a = p("fixture.rs:541:8 flow_operand_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:549:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:561:8 CtxMakeImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:567:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn flow_operand_bound_dyn() {
    let _a = p("fixture.rs:582:8 flow_operand_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:589:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:601:8 CtxDynImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:607:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:622:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:629:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:641:8 CtxBoundImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:647:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:662:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:669:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:681:8 CtxImplArgImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:687:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:702:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:710:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:722:8 CtxMakeImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:728:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:743:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:750:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:762:8 CtxDynImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:768:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

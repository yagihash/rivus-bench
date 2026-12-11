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
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:21:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    r ^ q.0
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:38:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:45:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:59:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    r ^ q.0
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:76:8 flow_left_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:83:8 flow_left_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:90:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:93:18 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:99:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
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
        let _a = p("fixture.rs:126:8 CtxImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:132:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:150:8 flow_left_iface");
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
        let _a = p("fixture.rs:163:8 CtxBoxE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:169:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        self.f = r ^ q.0;
    }
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:187:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:196:8 ctx_elem_e");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:202:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    [r ^ q.0]
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:219:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:227:8 ctx_out_e");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:233:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    *ctx_o = r ^ q.0;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:250:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:259:8 ctx_call_c");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:265:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    r ^ q.0
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:282:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:289:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:296:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:303:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    r ^ q.0
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:320:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:327:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:334:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:337:18 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:343:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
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
        let _a = p("fixture.rs:370:8 CtxImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:376:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:394:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:407:8 CtxBoxC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:413:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        self.f = r ^ q.0;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:431:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:440:8 ctx_elem_c");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:446:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    [r ^ q.0]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:463:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:471:8 ctx_out_c");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:477:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    *ctx_o = r ^ q.0;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:494:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:503:8 flow_left_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:510:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:522:8 CtxBoundImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:528:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:546:8 flow_left_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:553:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:565:8 CtxImplArgImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:571:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:589:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:597:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:609:8 CtxMakeImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:615:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:633:8 flow_left_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:640:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:652:8 CtxDynImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:658:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:676:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:683:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:695:8 CtxBoundImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:701:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:719:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:726:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:738:8 CtxImplArgImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:744:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:762:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:770:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:782:8 CtxMakeImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:788:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:806:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:813:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:825:8 CtxDynImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:831:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        r ^ q.0
    }
}

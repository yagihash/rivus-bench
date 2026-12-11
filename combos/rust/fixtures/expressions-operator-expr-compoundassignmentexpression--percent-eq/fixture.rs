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
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:20:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:37:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:43:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:55:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:72:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:78:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:84:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:87:18 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:92:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:118:8 CtxImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:123:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:141:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:152:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:161:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:178:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:186:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:203:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:208:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:217:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:234:8 ctx_call_c");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:239:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:256:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:262:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:268:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:274:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:291:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:297:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:303:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:306:18 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:311:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:337:8 CtxImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:342:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:360:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:371:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:380:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:397:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:405:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:422:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:427:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:436:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:453:8 flow_left_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:459:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:471:8 CtxBoundImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:476:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:494:8 flow_left_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:500:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:512:8 CtxImplArgImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:517:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:535:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:542:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:554:8 CtxMakeImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:559:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:577:8 flow_left_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:583:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:595:8 CtxDynImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:600:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:618:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:624:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:636:8 CtxBoundImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:641:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:659:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:665:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:677:8 CtxImplArgImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:682:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:700:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:707:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:719:8 CtxMakeImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:724:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:742:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:748:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:760:8 CtxDynImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:765:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

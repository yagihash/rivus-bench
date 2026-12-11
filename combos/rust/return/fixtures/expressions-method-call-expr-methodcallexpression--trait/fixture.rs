use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:24:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:37:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:44:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:61:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    r
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:74:8 flow_receiver_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:81:8 flow_receiver_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:88:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:100:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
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
        let _a = p("fixture.rs:123:8 CtxImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:132:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:146:8 flow_receiver_iface");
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
        let _a = p("fixture.rs:159:8 CtxBoxE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:168:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        self.f = r;
    }
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:182:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:191:8 ctx_elem_e");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:200:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:213:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:221:8 ctx_out_e");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:230:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:243:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:252:8 ctx_call_c");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:261:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:274:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:281:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:288:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:298:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:311:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:318:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:325:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:328:18 closure");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:337:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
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
        let _a = p("fixture.rs:360:8 CtxImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:369:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:383:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:396:8 CtxBoxC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:405:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:419:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:428:8 ctx_elem_c");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:437:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:450:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:458:8 ctx_out_c");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:467:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_receiver_bound() {
    let _a = p("fixture.rs:489:8 flow_receiver_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:496:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:508:8 CtxBoundImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:517:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn flow_receiver_impl_arg() {
    let _a = p("fixture.rs:531:8 flow_receiver_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:538:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:550:8 CtxImplArgImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:559:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn flow_receiver_impl_ret() {
    let _a = p("fixture.rs:573:8 flow_receiver_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:581:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:593:8 CtxMakeImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:602:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn flow_receiver_bound_dyn() {
    let _a = p("fixture.rs:616:8 flow_receiver_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:623:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:635:8 CtxDynImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:644:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:658:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:665:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:677:8 CtxBoundImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:686:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:700:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:707:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:719:8 CtxImplArgImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:728:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:742:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:750:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:762:8 CtxMakeImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:771:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:785:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:792:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:804:8 CtxDynImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:813:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

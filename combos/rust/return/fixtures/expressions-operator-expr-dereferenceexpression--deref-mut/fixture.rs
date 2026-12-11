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
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:21:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:28:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:41:8 flow_read_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:48:8 flow_read_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:55:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:62:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:69:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_file() {
    let _a = p("fixture.rs:82:8 flow_read_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_pkg() {
    let _a = p("fixture.rs:89:8 flow_read_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_closure() {
    let _a = p("fixture.rs:96:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:99:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:105:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:112:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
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
        let _a = p("fixture.rs:135:8 CtxImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:141:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:148:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn flow_read_iface() {
    let _a = p("fixture.rs:162:8 flow_read_iface");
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
        let _a = p("fixture.rs:175:8 CtxBoxE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:181:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:188:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        self.f = if crate::rt::d() { seen } else { w.0 };
    }
}

pub fn flow_read_field() {
    let _a = p("fixture.rs:202:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:211:8 ctx_elem_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:217:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:224:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    [if crate::rt::d() { seen } else { w.0 }]
}

pub fn flow_read_elem() {
    let _a = p("fixture.rs:237:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:245:8 ctx_out_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:251:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:258:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    *ctx_o = if crate::rt::d() { seen } else { w.0 };
}

pub fn flow_read_ref() {
    let _a = p("fixture.rs:271:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:280:8 ctx_call_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:286:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:293:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:306:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:313:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:320:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:327:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:334:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:347:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:354:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:361:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:364:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:370:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:377:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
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
        let _a = p("fixture.rs:400:8 CtxImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:406:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:413:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:427:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:440:8 CtxBoxC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:446:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:453:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        self.f = if crate::rt::d() { seen } else { w.0 };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:467:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:476:8 ctx_elem_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:482:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:489:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    [if crate::rt::d() { seen } else { w.0 }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:502:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:510:8 ctx_out_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:516:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:523:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    *ctx_o = if crate::rt::d() { seen } else { w.0 };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:536:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_read_bound() {
    let _a = p("fixture.rs:545:8 flow_read_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:552:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:564:8 CtxBoundImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:570:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:577:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn flow_read_impl_arg() {
    let _a = p("fixture.rs:591:8 flow_read_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:598:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:610:8 CtxImplArgImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:616:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:623:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn flow_read_impl_ret() {
    let _a = p("fixture.rs:637:8 flow_read_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:645:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:657:8 CtxMakeImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:663:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:670:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn flow_read_bound_dyn() {
    let _a = p("fixture.rs:684:8 flow_read_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:691:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:703:8 CtxDynImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:709:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:716:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:730:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:737:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:749:8 CtxBoundImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:755:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:762:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:776:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:783:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:795:8 CtxImplArgImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:801:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:808:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:822:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:830:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:842:8 CtxMakeImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:848:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:855:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:869:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:876:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:888:8 CtxDynImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:894:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:901:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:18:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:25:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:38:8 flow_read_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:44:8 flow_read_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:57:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:64:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_closure() {
    let _a = p("fixture.rs:77:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:80:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:86:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:93:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        sink(if crate::rt::d() { seen } else { w.0 });
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:115:8 CtxImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:121:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:128:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        sink(if crate::rt::d() { seen } else { w.0 });
    }
}

pub fn flow_read_iface() {
    let _a = p("fixture.rs:142:8 flow_read_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_read_field() {
    let _a = p("fixture.rs:153:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:163:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:170:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_elem() {
    let _a = p("fixture.rs:183:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:192:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:199:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:212:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_read_ref() {
    let _a = p("fixture.rs:217:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:227:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:234:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:247:8 ctx_call_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:253:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:260:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:273:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:279:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:285:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:292:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:299:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:312:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:315:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:321:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:328:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        sink(if crate::rt::d() { seen } else { w.0 });
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:350:8 CtxImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:356:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:363:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        sink(if crate::rt::d() { seen } else { w.0 });
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:377:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:388:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:398:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:405:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:418:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:427:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:434:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:447:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:452:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:462:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:469:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

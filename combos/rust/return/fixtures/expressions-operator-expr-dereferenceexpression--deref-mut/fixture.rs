use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:38:8 flow_read_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:45:8 flow_read_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:59:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:66:12 deref_mut");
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

pub fn flow_read_closure() {
    let _a = p("fixture.rs:79:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:82:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:88:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:95:16 deref_mut");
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
        let _a = p("fixture.rs:118:8 CtxImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:124:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:131:16 deref_mut");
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
    let _a = p("fixture.rs:145:8 flow_read_iface");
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
        let _a = p("fixture.rs:158:8 CtxBoxE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:164:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:171:16 deref_mut");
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
    let _a = p("fixture.rs:185:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:194:8 ctx_elem_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:200:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:207:12 deref_mut");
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
    let _a = p("fixture.rs:220:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:228:8 ctx_out_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:234:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:241:12 deref_mut");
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
    let _a = p("fixture.rs:254:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:263:8 ctx_call_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:269:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:276:12 deref_mut");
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
    let _a = p("fixture.rs:289:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:296:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:303:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:310:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:317:12 deref_mut");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:330:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:333:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:339:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:346:16 deref_mut");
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
        let _a = p("fixture.rs:369:8 CtxImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:375:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:382:16 deref_mut");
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
    let _a = p("fixture.rs:396:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:409:8 CtxBoxC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:415:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:422:16 deref_mut");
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
    let _a = p("fixture.rs:436:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:445:8 ctx_elem_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:451:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:458:12 deref_mut");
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
    let _a = p("fixture.rs:471:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:479:8 ctx_out_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:485:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:492:12 deref_mut");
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
    let _a = p("fixture.rs:505:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:23:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:36:8 flow_read_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:42:8 flow_read_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:60:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn flow_read_closure() {
    let _a = p("fixture.rs:73:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:76:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:87:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = 20;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:109:8 CtxImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:120:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = 20;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink(r);
    }
}

pub fn flow_read_iface() {
    let _a = p("fixture.rs:134:8 flow_read_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_read_field() {
    let _a = p("fixture.rs:145:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:160:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn flow_read_elem() {
    let _a = p("fixture.rs:173:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:187:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:200:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_read_ref() {
    let _a = p("fixture.rs:205:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:220:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:233:8 ctx_call_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:244:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:257:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:263:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:269:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:281:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:294:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:308:16 deref");
                &self.0
            }
        }
        let a = 10;
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:330:8 CtxImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:341:16 deref");
                &self.0
            }
        }
        let a = 10;
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:355:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:366:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:381:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:394:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:408:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:421:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:426:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:441:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

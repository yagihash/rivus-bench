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
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:20:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:25:12 set");
            self.0 = v;
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    m.0
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:38:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:45:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:58:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:63:12 set");
            self.0 = v;
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    m.0
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:76:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:83:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:90:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:93:18 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:98:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:103:16 set");
                self.0 = v;
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        m.0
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
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:131:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:136:16 set");
                self.0 = v;
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        m.0
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:150:8 flow_arg_iface");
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
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:168:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:173:16 set");
                self.0 = v;
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        self.f = m.0;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:187:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:196:8 ctx_elem_e");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:201:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:206:12 set");
            self.0 = v;
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    [m.0]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:219:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:227:8 ctx_out_e");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:232:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:237:12 set");
            self.0 = v;
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    *ctx_o = m.0;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:250:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:259:8 ctx_call_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:264:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:269:12 set");
            self.0 = v;
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    m.0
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
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:302:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:307:12 set");
            self.0 = v;
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    m.0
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
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:342:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:347:16 set");
                self.0 = v;
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        m.0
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
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:375:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:380:16 set");
                self.0 = v;
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        m.0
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
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:412:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:417:16 set");
                self.0 = v;
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let mut m = OvM(a);
        m.set(b);
        self.f = m.0;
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
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:445:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:450:12 set");
            self.0 = v;
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    [m.0]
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
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:476:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:481:12 set");
            self.0 = v;
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    *ctx_o = m.0;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:494:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

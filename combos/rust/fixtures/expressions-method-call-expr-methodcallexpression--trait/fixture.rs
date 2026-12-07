use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:37:8 flow_receiver_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:43:8 flow_receiver_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:59:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:72:8 flow_receiver_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:78:8 flow_receiver_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:84:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:87:18 closure");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:96:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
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
        let _a = p("fixture.rs:118:8 CtxImplE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:127:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        sink(r);
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:141:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:152:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:165:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:178:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:190:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:203:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:208:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:221:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:234:8 ctx_call_c");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:243:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:278:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:315:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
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
        let _a = p("fixture.rs:337:8 CtxImplC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:346:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        sink(r);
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:384:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:397:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:409:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:440:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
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
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:38:8 flow_receiver_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:44:8 flow_receiver_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:56:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:61:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:74:8 flow_receiver_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:80:8 flow_receiver_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:86:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:89:18 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:94:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:99:16 set");
                self.0 = v;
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
        let _a = p("fixture.rs:121:8 CtxImplE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:126:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:131:16 set");
                self.0 = v;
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
    let _a = p("fixture.rs:145:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:156:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:165:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:170:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:183:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:191:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:196:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:209:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:214:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:223:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:228:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:241:8 ctx_call_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:246:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:251:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:270:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:276:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:282:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:287:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:312:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:315:18 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:320:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:325:16 set");
                self.0 = v;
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
        let _a = p("fixture.rs:347:8 CtxImplC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:352:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:357:16 set");
                self.0 = v;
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
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:382:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:391:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:396:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:409:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:417:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:422:12 set");
            self.0 = v;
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
    let _a = p("fixture.rs:435:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:440:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:449:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:454:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:467:8 ctx_call_se");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:472:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:477:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_call() {
    let _a = p("fixture.rs:490:8 flow_receiver_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_receiver_string_generic() {
    let _a = p("fixture.rs:496:8 flow_receiver_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:502:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:508:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:513:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_file() {
    let _a = p("fixture.rs:526:8 flow_receiver_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_receiver_string_pkg() {
    let _a = p("fixture.rs:532:8 flow_receiver_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_receiver_string_closure() {
    let _a = p("fixture.rs:538:8 flow_receiver_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:541:18 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:546:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:551:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:573:8 CtxImplSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:578:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:583:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn flow_receiver_string_iface() {
    let _a = p("fixture.rs:597:8 flow_receiver_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_receiver_string_field() {
    let _a = p("fixture.rs:608:8 flow_receiver_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:617:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:622:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_elem() {
    let _a = p("fixture.rs:635:8 flow_receiver_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:643:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:648:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:661:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_string_ref() {
    let _a = p("fixture.rs:666:8 flow_receiver_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:675:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:680:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:693:8 ctx_call_sc");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:698:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:703:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:716:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:722:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:728:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:734:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:739:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:752:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:758:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:764:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:767:18 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:772:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:777:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:799:8 CtxImplSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:804:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:809:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:823:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:834:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:843:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:848:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:861:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:869:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:874:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:887:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:892:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:901:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("fixture.rs:906:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_bound() {
    let _a = p("fixture.rs:919:8 flow_receiver_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:925:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:937:8 CtxBoundImplE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:942:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:947:16 set");
                self.0 = v;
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

pub fn flow_receiver_impl_arg() {
    let _a = p("fixture.rs:961:8 flow_receiver_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:967:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:979:8 CtxImplArgImplE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:984:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:989:16 set");
                self.0 = v;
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

pub fn flow_receiver_impl_ret() {
    let _a = p("fixture.rs:1003:8 flow_receiver_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1010:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1022:8 CtxMakeImplE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1027:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1032:16 set");
                self.0 = v;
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

pub fn flow_receiver_bound_dyn() {
    let _a = p("fixture.rs:1046:8 flow_receiver_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1052:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1064:8 CtxDynImplE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1069:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1074:16 set");
                self.0 = v;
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1088:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1094:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1106:8 CtxBoundImplC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1111:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1116:16 set");
                self.0 = v;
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1130:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1136:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1148:8 CtxImplArgImplC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1153:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1158:16 set");
                self.0 = v;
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1172:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1179:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1191:8 CtxMakeImplC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1196:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1201:16 set");
                self.0 = v;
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1215:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1221:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1233:8 CtxDynImplC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1238:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1243:16 set");
                self.0 = v;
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

pub fn flow_receiver_string_bound() {
    let _a = p("fixture.rs:1257:8 flow_receiver_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1263:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1275:8 CtxBoundImplSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1280:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1285:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn flow_receiver_string_impl_arg() {
    let _a = p("fixture.rs:1299:8 flow_receiver_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1305:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1317:8 CtxImplArgImplSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1322:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1327:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn flow_receiver_string_impl_ret() {
    let _a = p("fixture.rs:1341:8 flow_receiver_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1348:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1360:8 CtxMakeImplSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1365:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1370:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn flow_receiver_string_bound_dyn() {
    let _a = p("fixture.rs:1384:8 flow_receiver_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1390:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1402:8 CtxDynImplSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1407:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1412:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1426:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1432:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1444:8 CtxBoundImplSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1449:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1454:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1468:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1474:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1486:8 CtxImplArgImplSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1491:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1496:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1510:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1517:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1529:8 CtxMakeImplSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1534:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1539:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1553:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1559:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1571:8 CtxDynImplSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:1576:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:1581:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = m.add(b);
        sink_string(r);
    }
}

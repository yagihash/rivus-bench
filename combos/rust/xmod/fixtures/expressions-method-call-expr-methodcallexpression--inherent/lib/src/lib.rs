#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:11:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:16:12 set");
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

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:29:8 ctx_xmod_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:34:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:39:12 set");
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

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:52:8 ctx_xmod_se");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:57:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:62:12 set");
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

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:75:8 ctx_xmod_sc");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:80:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:85:12 set");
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

pub fn ctx_xmod_deep_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:98:8 ctx_xmod_deep_e");
    ctx_xmod_inner_e(ctx_src);
}

fn ctx_xmod_inner_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:103:4 ctx_xmod_inner_e");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:108:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:113:12 set");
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

pub struct ClientE;

impl ClientE {
    pub fn open(ctx_src: i64) {
        let _a = p("lib/src/lib.rs:129:12 ClientE::open");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("lib/src/lib.rs:134:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("lib/src/lib.rs:139:16 set");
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

pub fn ctx_xmod_deep_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:153:8 ctx_xmod_deep_c");
    ctx_xmod_inner_c(ctx_src);
}

fn ctx_xmod_inner_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:158:4 ctx_xmod_inner_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:163:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:168:12 set");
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

pub struct ClientC;

impl ClientC {
    pub fn open(ctx_src: i64) {
        let _a = p("lib/src/lib.rs:184:12 ClientC::open");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("lib/src/lib.rs:189:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("lib/src/lib.rs:194:16 set");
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

pub fn ctx_xmod_deep_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:208:8 ctx_xmod_deep_se");
    ctx_xmod_inner_se(ctx_src);
}

fn ctx_xmod_inner_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:213:4 ctx_xmod_inner_se");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:218:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:223:12 set");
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

pub struct ClientSE;

impl ClientSE {
    pub fn open(ctx_src: String) {
        let _a = p("lib/src/lib.rs:239:12 ClientSE::open");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("lib/src/lib.rs:244:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("lib/src/lib.rs:249:16 set");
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

pub fn ctx_xmod_deep_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:263:8 ctx_xmod_deep_sc");
    ctx_xmod_inner_sc(ctx_src);
}

fn ctx_xmod_inner_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:268:4 ctx_xmod_inner_sc");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("lib/src/lib.rs:273:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("lib/src/lib.rs:278:12 set");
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

pub struct ClientSC;

impl ClientSC {
    pub fn open(ctx_src: String) {
        let _a = p("lib/src/lib.rs:294:12 ClientSC::open");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("lib/src/lib.rs:299:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("lib/src/lib.rs:304:16 set");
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

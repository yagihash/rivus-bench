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
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_call() {
    let _a = p("fixture.rs:41:8 flow_read_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_read_generic() {
    let _a = p("fixture.rs:47:8 flow_read_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:53:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:60:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:67:12 deref_mut");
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

pub fn flow_read_file() {
    let _a = p("fixture.rs:80:8 flow_read_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_read_pkg() {
    let _a = p("fixture.rs:86:8 flow_read_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_read_closure() {
    let _a = p("fixture.rs:92:8 flow_read_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:95:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:101:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:108:16 deref_mut");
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
        let _a = p("fixture.rs:130:8 CtxImplE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:136:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:143:16 deref_mut");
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
    let _a = p("fixture.rs:157:8 flow_read_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_read_field() {
    let _a = p("fixture.rs:168:8 flow_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:178:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:185:12 deref_mut");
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
    let _a = p("fixture.rs:198:8 flow_read_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:207:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:214:12 deref_mut");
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
    let _a = p("fixture.rs:227:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_read_ref() {
    let _a = p("fixture.rs:232:8 flow_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:242:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:249:12 deref_mut");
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
    let _a = p("fixture.rs:262:8 ctx_call_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:268:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:275:12 deref_mut");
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
    let _a = p("fixture.rs:288:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:294:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:300:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:307:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:314:12 deref_mut");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:327:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:333:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:339:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:342:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:348:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:355:16 deref_mut");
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
        let _a = p("fixture.rs:377:8 CtxImplC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:383:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:390:16 deref_mut");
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
    let _a = p("fixture.rs:404:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:415:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:425:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:432:12 deref_mut");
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
    let _a = p("fixture.rs:445:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:454:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:461:12 deref_mut");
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
    let _a = p("fixture.rs:474:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:479:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:489:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:496:12 deref_mut");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:509:8 ctx_call_se");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:515:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:522:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_string_call() {
    let _a = p("fixture.rs:535:8 flow_read_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_read_string_generic() {
    let _a = p("fixture.rs:541:8 flow_read_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:547:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:554:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:561:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_string_file() {
    let _a = p("fixture.rs:574:8 flow_read_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_read_string_pkg() {
    let _a = p("fixture.rs:580:8 flow_read_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_read_string_closure() {
    let _a = p("fixture.rs:586:8 flow_read_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:589:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:595:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:602:16 deref_mut");
                &mut self.0
            }
        }
        let a: String = ctx_src;
        let _k = "c30".to_string();
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = "c20".to_string();
        sink_string(if crate::rt::d() { seen } else { w.0 });
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:624:8 CtxImplSE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:630:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:637:16 deref_mut");
                &mut self.0
            }
        }
        let a: String = ctx_src;
        let _k = "c30".to_string();
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = "c20".to_string();
        sink_string(if crate::rt::d() { seen } else { w.0 });
    }
}

pub fn flow_read_string_iface() {
    let _a = p("fixture.rs:651:8 flow_read_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_read_string_field() {
    let _a = p("fixture.rs:662:8 flow_read_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:672:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:679:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn flow_read_string_elem() {
    let _a = p("fixture.rs:692:8 flow_read_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:701:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:708:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:721:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_read_string_ref() {
    let _a = p("fixture.rs:726:8 flow_read_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:736:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:743:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:756:8 ctx_call_sc");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:762:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:769:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:782:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:788:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:794:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:801:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:808:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:821:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:827:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:833:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:836:18 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:842:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:849:16 deref_mut");
                &mut self.0
            }
        }
        let a: String = "c10".to_string();
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = "c20".to_string();
        sink_string(if crate::rt::d() { seen } else { w.0 });
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:871:8 CtxImplSC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:877:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:884:16 deref_mut");
                &mut self.0
            }
        }
        let a: String = "c10".to_string();
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = "c20".to_string();
        sink_string(if crate::rt::d() { seen } else { w.0 });
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:898:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:909:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:919:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:926:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:939:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:948:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:955:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:968:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:973:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:983:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:990:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

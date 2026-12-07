use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:17:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:27:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:48:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:54:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:60:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:66:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:76:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:97:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:100:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:105:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:115:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = 30;
        let kv = ku.clone();
        let ka: i64 = ctx_src;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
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
        let _a = p("fixture.rs:145:8 CtxImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:150:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:160:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = 30;
        let kv = ku.clone();
        let ka: i64 = ctx_src;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:182:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:193:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:202:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:212:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:233:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:241:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:251:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:272:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:277:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:286:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:296:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:317:8 ctx_call_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:322:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:332:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:353:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:359:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:365:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:371:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:381:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:402:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:405:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:410:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:420:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = ctx_src;
        let kv = ku.clone();
        let ka: i64 = 10;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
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
        let _a = p("fixture.rs:450:8 CtxImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:455:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:465:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = ctx_src;
        let kv = ku.clone();
        let ka: i64 = 10;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:487:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:498:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:507:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:517:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:538:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:546:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:556:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:577:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:582:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:591:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:601:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:19:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:25:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:35:12 eq");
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
    let _a = p("fixture.rs:56:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:62:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:68:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:73:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:79:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:89:12 eq");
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

pub fn flow_left_file() {
    let _a = p("fixture.rs:110:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:116:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:122:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:125:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:129:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:135:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:145:16 eq");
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
        let _a = p("fixture.rs:175:8 CtxImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:179:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:185:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:195:16 eq");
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
    let _a = p("fixture.rs:217:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:228:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:236:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:242:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:252:12 eq");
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
    let _a = p("fixture.rs:273:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:280:12 FlKey::fl_key");
            self & 1
        }
    }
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:317:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:322:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:330:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:336:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:346:12 eq");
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
    let _a = p("fixture.rs:367:8 ctx_call_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:371:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:377:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:387:12 eq");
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
    let _a = p("fixture.rs:408:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:414:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:420:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:425:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:431:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:441:12 eq");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:462:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:468:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:474:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:477:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:481:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:487:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:497:16 eq");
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
        let _a = p("fixture.rs:527:8 CtxImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:531:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:537:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:547:16 eq");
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
    let _a = p("fixture.rs:569:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:580:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:588:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:594:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:604:12 eq");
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
    let _a = p("fixture.rs:625:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:632:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:638:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:648:12 eq");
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
    let _a = p("fixture.rs:669:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:674:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:682:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:688:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:698:12 eq");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:719:8 ctx_call_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:723:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:729:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:739:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_call() {
    let _a = p("fixture.rs:760:8 flow_left_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_left_string_generic() {
    let _a = p("fixture.rs:766:8 flow_left_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:772:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:777:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:783:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:793:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_file() {
    let _a = p("fixture.rs:814:8 flow_left_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_left_string_pkg() {
    let _a = p("fixture.rs:820:8 flow_left_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_left_string_closure() {
    let _a = p("fixture.rs:826:8 flow_left_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:829:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:833:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:839:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:849:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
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

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:879:8 CtxImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:883:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:889:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:899:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_string_iface() {
    let _a = p("fixture.rs:921:8 flow_left_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_left_string_field() {
    let _a = p("fixture.rs:932:8 flow_left_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:940:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:946:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:956:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_elem() {
    let _a = p("fixture.rs:977:8 flow_left_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:984:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:990:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1000:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1021:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref() {
    let _a = p("fixture.rs:1026:8 flow_left_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1034:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1040:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1050:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1071:8 ctx_call_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1075:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1081:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1091:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1112:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1118:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1124:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1129:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1135:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1145:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1166:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1172:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1178:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1181:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1185:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1191:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1201:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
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

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1231:8 CtxImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1235:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1241:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1251:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1273:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1284:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1292:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1298:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1308:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1329:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1336:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1342:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1352:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1373:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1378:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:1386:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1392:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1402:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:1423:8 flow_left_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1429:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1441:8 CtxBoundImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1445:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1451:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1461:16 eq");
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

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:1483:8 flow_left_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1489:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1501:8 CtxImplArgImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1505:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1511:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1521:16 eq");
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

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:1543:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1550:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1562:8 CtxMakeImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1566:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1572:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1582:16 eq");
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

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:1604:8 flow_left_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1610:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1622:8 CtxDynImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1626:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1632:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1642:16 eq");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1664:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1670:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1682:8 CtxBoundImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1686:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1692:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1702:16 eq");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1724:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1730:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1742:8 CtxImplArgImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1746:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1752:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1762:16 eq");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1784:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1791:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1803:8 CtxMakeImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1807:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1813:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1823:16 eq");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1845:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1851:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1863:8 CtxDynImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1867:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1873:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1883:16 eq");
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

pub fn flow_left_string_bound() {
    let _a = p("fixture.rs:1905:8 flow_left_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1911:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1923:8 CtxBoundImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1927:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1933:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1943:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_string_impl_arg() {
    let _a = p("fixture.rs:1965:8 flow_left_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1971:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1983:8 CtxImplArgImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:1987:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1993:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2003:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_string_impl_ret() {
    let _a = p("fixture.rs:2025:8 flow_left_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2032:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2044:8 CtxMakeImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2048:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2054:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2064:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_string_bound_dyn() {
    let _a = p("fixture.rs:2086:8 flow_left_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2092:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2104:8 CtxDynImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2108:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2114:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2124:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2146:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2152:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2164:8 CtxBoundImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2168:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2174:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2184:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2206:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2212:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2224:8 CtxImplArgImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2228:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2234:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2244:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2266:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2273:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2285:8 CtxMakeImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2289:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2295:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2305:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2327:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2333:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2345:8 CtxDynImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:2349:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2355:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2365:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

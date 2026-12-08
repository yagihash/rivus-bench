use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:20:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:31:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:37:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn flow_call_return_call() {
    let _a = p("fixture.rs:51:8 flow_call_return_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_call_return_generic() {
    let _a = p("fixture.rs:57:8 flow_call_return_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:63:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:69:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:80:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:86:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn flow_call_return_file() {
    let _a = p("fixture.rs:100:8 flow_call_return_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_call_return_pkg() {
    let _a = p("fixture.rs:106:8 flow_call_return_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_call_return_closure() {
    let _a = p("fixture.rs:112:8 flow_call_return_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:115:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:120:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:131:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:137:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:160:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:165:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:176:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:182:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let o = fl_make(a);
        let r = o.fl_n();
        sink(r);
    }
}

pub fn flow_call_return_iface() {
    let _a = p("fixture.rs:197:8 flow_call_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_call_return_field() {
    let _a = p("fixture.rs:208:8 flow_call_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:217:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:228:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:234:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn flow_call_return_elem() {
    let _a = p("fixture.rs:248:8 flow_call_return_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:256:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:267:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:273:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:287:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_call_return_ref() {
    let _a = p("fixture.rs:292:8 flow_call_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:301:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:312:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:318:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:332:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:337:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:348:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:354:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:368:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:374:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:380:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:386:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:397:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:403:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:417:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:423:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:429:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:432:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:437:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:448:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:454:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:477:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:482:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:493:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:499:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:514:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:525:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:534:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:545:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:551:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:565:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:573:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:584:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:590:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:604:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:609:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:618:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:629:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:635:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:649:8 ctx_call_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:654:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:665:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:671:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_call_return_string_call() {
    let _a = p("fixture.rs:685:8 flow_call_return_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_call_return_string_generic() {
    let _a = p("fixture.rs:691:8 flow_call_return_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:697:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:703:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:714:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:720:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_call_return_string_file() {
    let _a = p("fixture.rs:734:8 flow_call_return_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_call_return_string_pkg() {
    let _a = p("fixture.rs:740:8 flow_call_return_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_call_return_string_closure() {
    let _a = p("fixture.rs:746:8 flow_call_return_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:749:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:754:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:765:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:771:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:794:8 CtxImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:799:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:810:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:816:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let o = fl_make(a);
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn flow_call_return_string_iface() {
    let _a = p("fixture.rs:831:8 flow_call_return_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_call_return_string_field() {
    let _a = p("fixture.rs:842:8 flow_call_return_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:851:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:862:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:868:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_call_return_string_elem() {
    let _a = p("fixture.rs:882:8 flow_call_return_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:890:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:901:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:907:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:921:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_call_return_string_ref() {
    let _a = p("fixture.rs:926:8 flow_call_return_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:935:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:946:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:952:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:966:8 ctx_call_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:971:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:982:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:988:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1002:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1008:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1014:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1020:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1031:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1037:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1051:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1057:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1063:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1066:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1071:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1082:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1088:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:1111:8 CtxImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1116:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1127:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1133:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1148:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1159:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1168:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1179:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1185:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1199:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1207:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1218:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1224:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1238:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1243:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1252:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1263:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1269:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

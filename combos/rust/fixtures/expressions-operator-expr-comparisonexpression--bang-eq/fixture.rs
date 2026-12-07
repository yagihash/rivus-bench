use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:19:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:26:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:36:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:43:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:64:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:70:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:76:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:84:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:91:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:101:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:108:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:129:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:132:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:139:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:146:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:156:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:163:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a != b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x != y) as i64;
        sink(r * 2 + s);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:193:8 CtxImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:200:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:207:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:217:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:224:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a != b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x != y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:246:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:257:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:268:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:275:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:285:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:292:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:313:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:323:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:330:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:340:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:347:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:368:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:373:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:384:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:391:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:401:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:408:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:429:8 ctx_call_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:436:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:443:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:453:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:460:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:481:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:487:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:493:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:501:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:508:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:518:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:525:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:546:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:549:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:556:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:563:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:573:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:580:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a != b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x != y) as i64;
        sink(r * 2 + s);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:610:8 CtxImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:617:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:624:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:634:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:641:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a != b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x != y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:663:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:674:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:685:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:692:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:702:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:709:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:730:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:740:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:747:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:757:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:764:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:785:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:790:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:801:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:808:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:818:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:825:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    sink(r * 2 + s);
}

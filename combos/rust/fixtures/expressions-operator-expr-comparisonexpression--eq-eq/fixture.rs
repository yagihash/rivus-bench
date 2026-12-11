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
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:22:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:29:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:39:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:46:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:67:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:73:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:79:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:87:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:94:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:104:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:111:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:132:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:138:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:144:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:147:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:154:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:161:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:171:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:178:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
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
        let _a = p("fixture.rs:208:8 CtxImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:215:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:222:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:232:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:239:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:261:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:272:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:283:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:290:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:300:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:307:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:328:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:338:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:345:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:355:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:362:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:388:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:399:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:406:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:416:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:423:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:444:8 ctx_call_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:451:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:458:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:468:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:475:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:496:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:502:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:508:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:516:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:523:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:533:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:540:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:561:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:567:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:573:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:576:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:583:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:590:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:600:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:607:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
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
        let _a = p("fixture.rs:637:8 CtxImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:644:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:651:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:661:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:668:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:690:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:701:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:712:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:719:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:729:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:736:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:757:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:767:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:774:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:784:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:791:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:812:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:817:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:828:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:835:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:845:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:852:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:873:8 ctx_call_se");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:880:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:887:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:897:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:904:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_string_call() {
    let _a = p("fixture.rs:925:8 flow_left_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_left_string_generic() {
    let _a = p("fixture.rs:931:8 flow_left_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:937:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:945:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:952:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:962:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:969:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_string_file() {
    let _a = p("fixture.rs:990:8 flow_left_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_left_string_pkg() {
    let _a = p("fixture.rs:996:8 flow_left_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_left_string_closure() {
    let _a = p("fixture.rs:1002:8 flow_left_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1005:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1012:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1019:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1029:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1036:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1066:8 CtxImplSE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1073:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1080:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1090:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1097:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_string_iface() {
    let _a = p("fixture.rs:1119:8 flow_left_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_left_string_field() {
    let _a = p("fixture.rs:1130:8 flow_left_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1141:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1148:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1158:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1165:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_string_elem() {
    let _a = p("fixture.rs:1186:8 flow_left_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1196:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1203:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1213:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1220:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1241:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref() {
    let _a = p("fixture.rs:1246:8 flow_left_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1257:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1264:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1274:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1281:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1302:8 ctx_call_sc");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1309:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1316:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1326:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1333:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1354:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1360:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1366:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1374:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1381:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1391:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1398:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1419:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1425:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1431:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1434:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1441:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1448:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1458:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1465:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1495:8 CtxImplSC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1502:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1509:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1519:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1526:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1548:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1559:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1570:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1577:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1587:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1594:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1615:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1625:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1632:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1642:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1649:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1670:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1675:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:1686:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:1693:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:1703:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:1710:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a == b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x == y) as i64;
    sink(r * 2 + s);
}

pub fn flow_left_bound() {
    let _a = p("fixture.rs:1731:8 flow_left_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1737:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1749:8 CtxBoundImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1756:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1763:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1773:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1780:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:1802:8 flow_left_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1808:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1820:8 CtxImplArgImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1827:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1834:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1844:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1851:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:1873:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1880:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1892:8 CtxMakeImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1899:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1906:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1916:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1923:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:1945:8 flow_left_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1951:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1963:8 CtxDynImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:1970:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:1977:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:1987:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:1994:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:2016:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:2022:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2034:8 CtxBoundImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2041:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2048:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2058:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2065:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:2087:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:2093:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2105:8 CtxImplArgImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2112:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2119:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2129:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2136:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:2158:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:2165:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2177:8 CtxMakeImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2184:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2191:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2201:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2208:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:2230:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:2236:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2248:8 CtxDynImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2255:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2262:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2272:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2279:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_string_bound() {
    let _a = p("fixture.rs:2301:8 flow_left_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2307:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2319:8 CtxBoundImplSE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2326:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2333:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2343:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2350:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_string_impl_arg() {
    let _a = p("fixture.rs:2372:8 flow_left_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:2378:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2390:8 CtxImplArgImplSE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2397:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2404:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2414:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2421:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_string_impl_ret() {
    let _a = p("fixture.rs:2443:8 flow_left_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2450:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2462:8 CtxMakeImplSE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2469:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2476:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2486:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2493:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn flow_left_string_bound_dyn() {
    let _a = p("fixture.rs:2515:8 flow_left_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2521:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2533:8 CtxDynImplSE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2540:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2547:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2557:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2564:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2586:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2592:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2604:8 CtxBoundImplSC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2611:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2618:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2628:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2635:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2657:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2663:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2675:8 CtxImplArgImplSC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2682:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2689:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2699:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2706:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2728:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2735:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2747:8 CtxMakeImplSC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2754:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2761:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2771:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2778:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2800:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2806:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2818:8 CtxDynImplSC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:2825:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:2832:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:2842:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:2849:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a == b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x == y) as i64;
        sink(r * 2 + s);
    }
}

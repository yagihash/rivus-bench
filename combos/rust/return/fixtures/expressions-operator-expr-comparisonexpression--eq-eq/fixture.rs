use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    r * 2 + s
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:67:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:74:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:81:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:89:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:96:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:106:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:113:12 partial_cmp");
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
    r * 2 + s
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:134:8 flow_left_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:141:8 flow_left_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:148:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:151:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:158:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:165:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:175:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:182:16 partial_cmp");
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
        r * 2 + s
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
        let _a = p("fixture.rs:213:8 CtxImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:220:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:227:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:237:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:244:16 partial_cmp");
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
        r * 2 + s
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:266:8 flow_left_iface");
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
        let _a = p("fixture.rs:279:8 CtxBoxE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:286:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:293:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:303:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:310:16 partial_cmp");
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
        self.f = r * 2 + s;
    }
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:332:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:341:8 ctx_elem_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:348:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:355:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:365:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:372:12 partial_cmp");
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
    [r * 2 + s]
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:393:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:401:8 ctx_out_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:408:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:415:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:425:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:432:12 partial_cmp");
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
    *ctx_o = r * 2 + s;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:453:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:462:8 ctx_call_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:469:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:476:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:486:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:493:12 partial_cmp");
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
    r * 2 + s
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:514:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:521:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:528:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:536:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:543:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:553:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:560:12 partial_cmp");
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
    r * 2 + s
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:581:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:588:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:595:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:598:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:605:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:612:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:622:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:629:16 partial_cmp");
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
        r * 2 + s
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
        let _a = p("fixture.rs:660:8 CtxImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:667:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:674:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:684:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:691:16 partial_cmp");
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
        r * 2 + s
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:713:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:726:8 CtxBoxC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:733:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:740:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:750:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:757:16 partial_cmp");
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
        self.f = r * 2 + s;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:779:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:788:8 ctx_elem_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:795:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:802:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:812:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:819:12 partial_cmp");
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
    [r * 2 + s]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:840:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:848:8 ctx_out_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:855:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:862:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:872:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:879:12 partial_cmp");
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
    *ctx_o = r * 2 + s;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:900:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

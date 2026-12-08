use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    let _a = p("fixture.rs:64:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:71:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:78:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:86:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:93:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:103:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:110:12 partial_cmp");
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

pub fn flow_left_closure() {
    let _a = p("fixture.rs:131:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:134:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:141:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:148:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:158:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:165:16 partial_cmp");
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
        let _a = p("fixture.rs:196:8 CtxImplE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:203:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:210:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:220:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:227:16 partial_cmp");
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
    let _a = p("fixture.rs:249:8 flow_left_iface");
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
        let _a = p("fixture.rs:262:8 CtxBoxE::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:269:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:276:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:286:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:293:16 partial_cmp");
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
    let _a = p("fixture.rs:315:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:324:8 ctx_elem_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:331:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:338:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:348:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:355:12 partial_cmp");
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
    let _a = p("fixture.rs:376:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:384:8 ctx_out_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:391:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:398:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:408:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:415:12 partial_cmp");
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
    let _a = p("fixture.rs:436:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:445:8 ctx_call_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:452:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:459:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:469:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:476:12 partial_cmp");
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
    let _a = p("fixture.rs:497:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:504:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:511:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:519:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:526:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:536:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:543:12 partial_cmp");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:564:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:567:18 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:574:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:581:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:591:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:598:16 partial_cmp");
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
        let _a = p("fixture.rs:629:8 CtxImplC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:636:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:643:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:653:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:660:16 partial_cmp");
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
    let _a = p("fixture.rs:682:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:695:8 CtxBoxC::run");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:702:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:709:16 key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:719:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:726:16 partial_cmp");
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
    let _a = p("fixture.rs:748:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:757:8 ctx_elem_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:764:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:771:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:781:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:788:12 partial_cmp");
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
    let _a = p("fixture.rs:809:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:817:8 ctx_out_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:824:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:831:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:841:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:848:12 partial_cmp");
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
    let _a = p("fixture.rs:869:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

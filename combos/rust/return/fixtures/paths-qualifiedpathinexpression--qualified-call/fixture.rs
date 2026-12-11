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
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:49:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:56:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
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
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    r
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:98:8 flow_receiver_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:105:8 flow_receiver_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:112:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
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
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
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
        let _a = p("fixture.rs:159:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:164:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:175:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:181:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:194:8 flow_receiver_iface");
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
        let _a = p("fixture.rs:207:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:212:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:223:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:229:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        self.f = r;
    }
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:242:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:251:8 ctx_elem_e");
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
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:285:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:293:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:298:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:309:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:315:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:327:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:336:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:341:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:352:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:358:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:370:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:377:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:384:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:390:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:401:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:407:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:419:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:426:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:433:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:436:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:441:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:452:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:458:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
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
        let _a = p("fixture.rs:480:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:485:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:496:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:502:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:515:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:528:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:533:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:544:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:550:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:563:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:572:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:577:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:588:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:594:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:606:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:614:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:619:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:630:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:636:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:648:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_receiver_bound() {
    let _a = p("fixture.rs:657:8 flow_receiver_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:664:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:676:8 CtxBoundImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:681:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:692:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:698:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn flow_receiver_impl_arg() {
    let _a = p("fixture.rs:711:8 flow_receiver_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:718:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:730:8 CtxImplArgImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:735:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:746:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:752:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn flow_receiver_impl_ret() {
    let _a = p("fixture.rs:765:8 flow_receiver_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:773:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:785:8 CtxMakeImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:790:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:801:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:807:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn flow_receiver_bound_dyn() {
    let _a = p("fixture.rs:820:8 flow_receiver_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:827:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:839:8 CtxDynImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:844:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:855:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:861:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:874:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:881:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:893:8 CtxBoundImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:898:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:909:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:915:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:928:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:935:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:947:8 CtxImplArgImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:952:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:963:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:969:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:982:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:990:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1002:8 CtxMakeImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1007:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1018:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1024:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1037:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1044:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1056:8 CtxDynImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1061:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1072:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1078:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        r
    }
}

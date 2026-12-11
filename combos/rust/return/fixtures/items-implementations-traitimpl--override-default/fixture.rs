use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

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
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:29:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:37:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:43:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:47:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    r
}

pub fn flow_default_body_call() {
    let _a = p("fixture.rs:65:8 flow_default_body_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_generic() {
    let _a = p("fixture.rs:72:8 flow_default_body_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:79:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:85:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:94:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:102:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:108:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:112:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    r
}

pub fn flow_default_body_file() {
    let _a = p("fixture.rs:130:8 flow_default_body_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_pkg() {
    let _a = p("fixture.rs:137:8 flow_default_body_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_closure() {
    let _a = p("fixture.rs:144:8 flow_default_body_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:147:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:152:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:161:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:169:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:175:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:179:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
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
        let _a = p("fixture.rs:207:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:212:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:221:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:229:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:235:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:239:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn flow_default_body_iface() {
    let _a = p("fixture.rs:258:8 flow_default_body_iface");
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
        let _a = p("fixture.rs:271:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:276:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:285:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:293:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:299:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:303:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        self.f = r;
    }
}

pub fn flow_default_body_field() {
    let _a = p("fixture.rs:322:8 flow_default_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:331:8 ctx_elem_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:336:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:345:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:353:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:359:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:363:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    [r]
}

pub fn flow_default_body_elem() {
    let _a = p("fixture.rs:381:8 flow_default_body_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:389:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:394:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:403:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:411:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:417:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:421:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    *ctx_o = r;
}

pub fn flow_default_body_ref() {
    let _a = p("fixture.rs:439:8 flow_default_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:448:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:453:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:462:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:470:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:476:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:480:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:498:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:505:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:512:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:518:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:527:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:535:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:541:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:545:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:563:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:570:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:577:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:580:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:585:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:594:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:602:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:608:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:612:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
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
        let _a = p("fixture.rs:640:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:645:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:654:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:662:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:668:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:672:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:691:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:704:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:709:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:718:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:726:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:732:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:736:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:755:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:764:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:769:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:778:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:786:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:792:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:796:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:814:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:822:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:827:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:836:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:844:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:850:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:854:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:872:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_default_body_bound() {
    let _a = p("fixture.rs:881:8 flow_default_body_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:888:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:900:8 CtxBoundImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:905:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:914:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:922:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:928:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:932:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn flow_default_body_impl_arg() {
    let _a = p("fixture.rs:951:8 flow_default_body_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:958:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:970:8 CtxImplArgImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:975:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:984:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:992:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:998:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1002:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn flow_default_body_impl_ret() {
    let _a = p("fixture.rs:1021:8 flow_default_body_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1029:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1041:8 CtxMakeImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1046:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1055:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1063:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1069:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1073:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn flow_default_body_bound_dyn() {
    let _a = p("fixture.rs:1092:8 flow_default_body_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1099:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1111:8 CtxDynImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1116:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1125:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1133:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1139:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1143:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1162:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1169:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1181:8 CtxBoundImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1186:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1195:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1203:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1209:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1213:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1232:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1239:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1251:8 CtxImplArgImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1256:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1265:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1273:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1279:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1283:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1302:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1310:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1322:8 CtxMakeImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1327:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1336:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1344:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1350:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1354:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1373:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1380:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1392:8 CtxDynImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1397:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1406:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1414:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1420:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1424:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: 10 };
        let y = FlY { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        r
    }
}

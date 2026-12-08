use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:17:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:26:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:34:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:40:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:44:12 FlY::fl_m");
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
    let _a = p("fixture.rs:62:8 flow_default_body_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_generic() {
    let _a = p("fixture.rs:69:8 flow_default_body_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:76:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:82:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:91:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:99:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:105:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:109:12 FlY::fl_m");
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

pub fn flow_default_body_closure() {
    let _a = p("fixture.rs:127:8 flow_default_body_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:130:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:135:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:144:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:152:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:158:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:162:16 FlY::fl_m");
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
        let _a = p("fixture.rs:190:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:195:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:204:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:212:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:218:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:222:16 FlY::fl_m");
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
    let _a = p("fixture.rs:241:8 flow_default_body_iface");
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
        let _a = p("fixture.rs:254:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:259:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:268:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:276:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:282:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:286:16 FlY::fl_m");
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
    let _a = p("fixture.rs:305:8 flow_default_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:314:8 ctx_elem_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:319:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:328:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:336:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:342:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:346:12 FlY::fl_m");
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
    let _a = p("fixture.rs:364:8 flow_default_body_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:372:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:377:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:386:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:394:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:400:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:404:12 FlY::fl_m");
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
    let _a = p("fixture.rs:422:8 flow_default_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:431:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:436:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:445:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:453:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:459:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:463:12 FlY::fl_m");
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
    let _a = p("fixture.rs:481:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:488:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:495:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:501:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:510:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:518:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:524:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:528:12 FlY::fl_m");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:546:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:549:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:554:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:563:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:571:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:577:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:581:16 FlY::fl_m");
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
        let _a = p("fixture.rs:609:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:614:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:623:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:631:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:637:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:641:16 FlY::fl_m");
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
    let _a = p("fixture.rs:660:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:673:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:678:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:687:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:695:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:701:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:705:16 FlY::fl_m");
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
    let _a = p("fixture.rs:724:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:733:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:738:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:747:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:755:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:761:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:765:12 FlY::fl_m");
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
    let _a = p("fixture.rs:783:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:791:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:796:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:805:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:813:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:819:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:823:12 FlY::fl_m");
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
    let _a = p("fixture.rs:841:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

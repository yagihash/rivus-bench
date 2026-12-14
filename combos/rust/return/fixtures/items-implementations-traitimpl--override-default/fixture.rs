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
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:19:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:25:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:34:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:42:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:48:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:52:12 FlY::fl_m");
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
    let _a = p("fixture.rs:70:8 flow_default_body_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_generic() {
    let _a = p("fixture.rs:77:8 flow_default_body_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:84:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:89:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:95:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:104:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:112:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:118:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:122:12 FlY::fl_m");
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
    let _a = p("fixture.rs:140:8 flow_default_body_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_pkg() {
    let _a = p("fixture.rs:147:8 flow_default_body_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_default_body_closure() {
    let _a = p("fixture.rs:154:8 flow_default_body_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:157:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:161:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:167:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:176:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:184:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:190:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:194:16 FlY::fl_m");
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
        let _a = p("fixture.rs:222:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:226:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:232:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:241:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:249:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:255:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:259:16 FlY::fl_m");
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
    let _a = p("fixture.rs:278:8 flow_default_body_iface");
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
        let _a = p("fixture.rs:291:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:295:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:301:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:310:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:318:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:324:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:328:16 FlY::fl_m");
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
    let _a = p("fixture.rs:347:8 flow_default_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:356:8 ctx_elem_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:360:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:366:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:375:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:383:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:389:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:393:12 FlY::fl_m");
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
    let _a = p("fixture.rs:411:8 flow_default_body_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:419:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:423:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:429:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:438:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:446:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:452:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:456:12 FlY::fl_m");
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
    let _a = p("fixture.rs:474:8 flow_default_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:483:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:487:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:493:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:502:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:510:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:516:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:520:12 FlY::fl_m");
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
    let _a = p("fixture.rs:538:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:545:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:552:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:557:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:563:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:572:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:580:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:586:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:590:12 FlY::fl_m");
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
    let _a = p("fixture.rs:608:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:615:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:622:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:625:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:629:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:635:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:644:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:652:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:658:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:662:16 FlY::fl_m");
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
        let _a = p("fixture.rs:690:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:694:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:700:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:709:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:717:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:723:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:727:16 FlY::fl_m");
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
    let _a = p("fixture.rs:746:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:759:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:763:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:769:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:778:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:786:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:792:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:796:16 FlY::fl_m");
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
    let _a = p("fixture.rs:815:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:824:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:828:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:834:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:843:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:851:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:857:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:861:12 FlY::fl_m");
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
    let _a = p("fixture.rs:879:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:887:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:891:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:897:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:906:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:914:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:920:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:924:12 FlY::fl_m");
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
    let _a = p("fixture.rs:942:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_default_body_bound() {
    let _a = p("fixture.rs:951:8 flow_default_body_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:958:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:970:8 CtxBoundImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:974:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:980:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:989:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:997:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1003:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1007:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1026:8 flow_default_body_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1033:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1045:8 CtxImplArgImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1049:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1055:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1064:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1072:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1078:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1082:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1101:8 flow_default_body_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1109:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1121:8 CtxMakeImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1125:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1131:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1140:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1148:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1154:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1158:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1177:8 flow_default_body_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1184:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1196:8 CtxDynImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1200:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1206:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1215:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1223:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1229:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1233:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1252:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1259:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1271:8 CtxBoundImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1275:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1281:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1290:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1298:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1304:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1308:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1327:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1334:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1346:8 CtxImplArgImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1350:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1356:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1365:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1373:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1379:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1383:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1402:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1410:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1422:8 CtxMakeImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1426:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1432:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1441:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1449:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1455:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1459:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1478:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1485:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1497:8 CtxDynImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1501:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1507:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1516:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1524:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1530:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1534:16 FlY::fl_m");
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

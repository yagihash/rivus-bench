use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_default_body_call() {
    let _a = p("fixture.rs:70:8 flow_default_body_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_default_body_generic() {
    let _a = p("fixture.rs:76:8 flow_default_body_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:82:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:87:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:93:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:102:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:110:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:116:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:120:12 FlY::fl_m");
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
    sink(r);
}

pub fn flow_default_body_file() {
    let _a = p("fixture.rs:138:8 flow_default_body_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_default_body_pkg() {
    let _a = p("fixture.rs:144:8 flow_default_body_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_default_body_closure() {
    let _a = p("fixture.rs:150:8 flow_default_body_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:153:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:157:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:163:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:172:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:180:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:186:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:190:16 FlY::fl_m");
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
        let _a = p("fixture.rs:217:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:221:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:227:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:236:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:244:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:250:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:254:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn flow_default_body_iface() {
    let _a = p("fixture.rs:273:8 flow_default_body_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_default_body_field() {
    let _a = p("fixture.rs:284:8 flow_default_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:292:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:298:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:307:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:315:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:321:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:325:12 FlY::fl_m");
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
    sink(r);
}

pub fn flow_default_body_elem() {
    let _a = p("fixture.rs:343:8 flow_default_body_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:350:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:356:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:365:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:373:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:379:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:383:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:401:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_default_body_ref() {
    let _a = p("fixture.rs:406:8 flow_default_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:414:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:420:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:429:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:437:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:443:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:447:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:465:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:469:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:475:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:484:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:492:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:498:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:502:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:520:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:526:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:532:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:537:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:543:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:552:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:560:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:566:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:570:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:588:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:594:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:600:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:603:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:607:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:613:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:622:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:630:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:636:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:640:16 FlY::fl_m");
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
        let _a = p("fixture.rs:667:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:671:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:677:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:686:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:694:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:700:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:704:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:723:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:734:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:742:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:748:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:757:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:765:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:771:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:775:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:793:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:800:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:806:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:815:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:823:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:829:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:833:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:851:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:856:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:864:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:870:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:879:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:887:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:893:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:897:12 FlY::fl_m");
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
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:915:8 ctx_call_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:919:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:925:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:934:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:942:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:948:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:952:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn flow_default_body_string_call() {
    let _a = p("fixture.rs:970:8 flow_default_body_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_default_body_string_generic() {
    let _a = p("fixture.rs:976:8 flow_default_body_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:982:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:987:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:993:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1002:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1010:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1016:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1020:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn flow_default_body_string_file() {
    let _a = p("fixture.rs:1038:8 flow_default_body_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_default_body_string_pkg() {
    let _a = p("fixture.rs:1044:8 flow_default_body_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_default_body_string_closure() {
    let _a = p("fixture.rs:1050:8 flow_default_body_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1053:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1057:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1063:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1072:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1080:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1086:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1090:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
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
        let _a = p("fixture.rs:1117:8 CtxImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1121:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1127:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1136:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1144:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1150:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1154:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn flow_default_body_string_iface() {
    let _a = p("fixture.rs:1173:8 flow_default_body_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_default_body_string_field() {
    let _a = p("fixture.rs:1184:8 flow_default_body_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1192:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1198:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1207:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1215:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1221:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1225:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn flow_default_body_string_elem() {
    let _a = p("fixture.rs:1243:8 flow_default_body_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1250:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1256:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1265:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1273:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1279:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1283:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1301:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_default_body_string_ref() {
    let _a = p("fixture.rs:1306:8 flow_default_body_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1314:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1320:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1329:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1337:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1343:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1347:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1365:8 ctx_call_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1369:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1375:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1384:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1392:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1398:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1402:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1420:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1426:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1432:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1437:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1443:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1452:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1460:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1466:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1470:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1488:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1494:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1500:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1503:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1507:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1513:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1522:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1530:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1536:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1540:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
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
        let _a = p("fixture.rs:1567:8 CtxImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1571:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1577:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1586:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1594:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1600:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1604:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1623:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1634:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1642:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1648:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1657:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1665:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1671:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1675:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1693:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1700:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1706:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1715:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1723:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1729:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1733:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1751:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1756:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1764:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1770:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1779:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1787:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1793:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1797:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn flow_default_body_bound() {
    let _a = p("fixture.rs:1815:8 flow_default_body_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1821:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1833:8 CtxBoundImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1837:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1843:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1852:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1860:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1866:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1870:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn flow_default_body_impl_arg() {
    let _a = p("fixture.rs:1889:8 flow_default_body_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1895:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1907:8 CtxImplArgImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1911:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1917:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1926:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1934:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1940:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1944:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn flow_default_body_impl_ret() {
    let _a = p("fixture.rs:1963:8 flow_default_body_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1970:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1982:8 CtxMakeImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1986:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1992:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2001:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2009:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2015:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2019:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn flow_default_body_bound_dyn() {
    let _a = p("fixture.rs:2038:8 flow_default_body_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:2044:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2056:8 CtxDynImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2060:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2066:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2075:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2083:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2089:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2093:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:2112:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:2118:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2130:8 CtxBoundImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2134:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2140:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2149:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2157:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2163:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2167:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:2186:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:2192:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2204:8 CtxImplArgImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2208:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2214:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2223:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2231:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2237:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2241:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:2260:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:2267:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2279:8 CtxMakeImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2283:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2289:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2298:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2306:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2312:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2316:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:2335:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:2341:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2353:8 CtxDynImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2357:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2363:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2372:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2380:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2386:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2390:16 FlY::fl_m");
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
        sink(r);
    }
}

pub fn flow_default_body_string_bound() {
    let _a = p("fixture.rs:2409:8 flow_default_body_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2415:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2427:8 CtxBoundImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2431:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2437:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2446:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2454:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2460:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2464:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn flow_default_body_string_impl_arg() {
    let _a = p("fixture.rs:2483:8 flow_default_body_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:2489:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2501:8 CtxImplArgImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2505:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2511:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2520:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2528:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2534:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2538:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn flow_default_body_string_impl_ret() {
    let _a = p("fixture.rs:2557:8 flow_default_body_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2564:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2576:8 CtxMakeImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2580:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2586:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2595:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2603:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2609:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2613:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn flow_default_body_string_bound_dyn() {
    let _a = p("fixture.rs:2632:8 flow_default_body_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2638:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2650:8 CtxDynImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2654:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2660:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2669:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2677:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2683:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2687:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: ctx_src };
        let y = FlY { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2706:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2712:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2724:8 CtxBoundImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2728:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2734:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2743:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2751:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2757:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2761:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2780:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2786:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2798:8 CtxImplArgImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2802:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2808:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2817:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2825:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2831:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2835:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2854:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2861:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2873:8 CtxMakeImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2877:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2883:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2892:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2900:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2906:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2910:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2929:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2935:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2947:8 CtxDynImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2951:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2957:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2966:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2974:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2980:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:2984:16 FlY::fl_m");
                let v = self.fl_v();
                v.fl_bump()
            }
        }
        let x = FlX { v: "c10".to_string() };
        let y = FlY { v: "c20".to_string() };
        let u: String = ctx_src;
        let r;
        if crate::rt::d() {
            r = x.fl_m();
        } else {
            r = y.fl_m();
        }
        sink_string(r);
    }
}

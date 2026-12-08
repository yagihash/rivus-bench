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
    sink(r);
}

pub fn flow_default_body_call() {
    let _a = p("fixture.rs:65:8 flow_default_body_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_default_body_generic() {
    let _a = p("fixture.rs:71:8 flow_default_body_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:77:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:83:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:92:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:100:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:106:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:110:12 FlY::fl_m");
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
    let _a = p("fixture.rs:128:8 flow_default_body_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_default_body_pkg() {
    let _a = p("fixture.rs:134:8 flow_default_body_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_default_body_closure() {
    let _a = p("fixture.rs:140:8 flow_default_body_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:143:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:148:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:157:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:165:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:171:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:175:16 FlY::fl_m");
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
        let _a = p("fixture.rs:202:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:207:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:216:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:224:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:230:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:234:16 FlY::fl_m");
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
    let _a = p("fixture.rs:253:8 flow_default_body_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_default_body_field() {
    let _a = p("fixture.rs:264:8 flow_default_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:273:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:282:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:290:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:296:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:300:12 FlY::fl_m");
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
    let _a = p("fixture.rs:318:8 flow_default_body_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:326:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:335:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:343:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:349:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:353:12 FlY::fl_m");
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
    let _a = p("fixture.rs:371:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_default_body_ref() {
    let _a = p("fixture.rs:376:8 flow_default_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:385:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:394:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:402:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:408:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:412:12 FlY::fl_m");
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
    let _a = p("fixture.rs:430:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:435:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:444:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:452:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:458:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:462:12 FlY::fl_m");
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
    let _a = p("fixture.rs:480:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:486:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:492:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:498:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:507:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:515:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:521:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:525:12 FlY::fl_m");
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
    let _a = p("fixture.rs:543:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:549:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:555:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:558:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:563:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:572:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:580:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:586:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:590:16 FlY::fl_m");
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
        let _a = p("fixture.rs:617:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:622:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:631:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:639:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:645:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:649:16 FlY::fl_m");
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
    let _a = p("fixture.rs:668:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:679:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:688:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:697:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:705:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:711:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:715:12 FlY::fl_m");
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
    let _a = p("fixture.rs:733:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:741:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:750:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:758:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:764:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:768:12 FlY::fl_m");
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
    let _a = p("fixture.rs:786:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:791:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:800:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:809:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:817:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:823:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:827:12 FlY::fl_m");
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
    let _a = p("fixture.rs:845:8 ctx_call_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:850:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:859:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:867:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:873:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:877:12 FlY::fl_m");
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
    let _a = p("fixture.rs:895:8 flow_default_body_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_default_body_string_generic() {
    let _a = p("fixture.rs:901:8 flow_default_body_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:907:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:913:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:922:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:930:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:936:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:940:12 FlY::fl_m");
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
    let _a = p("fixture.rs:958:8 flow_default_body_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_default_body_string_pkg() {
    let _a = p("fixture.rs:964:8 flow_default_body_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_default_body_string_closure() {
    let _a = p("fixture.rs:970:8 flow_default_body_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:973:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:978:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:987:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:995:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1001:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1005:16 FlY::fl_m");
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
        let _a = p("fixture.rs:1032:8 CtxImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1037:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1046:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1054:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1060:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1064:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1083:8 flow_default_body_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_default_body_string_field() {
    let _a = p("fixture.rs:1094:8 flow_default_body_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1103:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1112:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1120:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1126:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1130:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1148:8 flow_default_body_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1156:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1165:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1173:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1179:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1183:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1201:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_default_body_string_ref() {
    let _a = p("fixture.rs:1206:8 flow_default_body_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1215:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1224:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1232:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1238:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1242:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1260:8 ctx_call_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1265:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1274:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1282:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1288:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1292:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1310:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1316:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1322:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1328:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1337:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1345:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1351:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1355:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1373:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1379:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1385:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1388:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1393:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1402:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1410:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1416:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1420:16 FlY::fl_m");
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
        let _a = p("fixture.rs:1447:8 CtxImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1452:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlG<T> {
            fn fl_v(&self) -> T;
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1461:16 FlG::fl_m");
                self.fl_v()
            }
        }
        struct FlX<T> { v: T }
        struct FlY<T> { v: T }
        impl<T: Clone> FlG<T> for FlX<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1469:16 FlX::fl_v");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlG<T> for FlY<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1475:16 FlY::fl_v");
                self.v.clone()
            }
            fn fl_m(&self) -> T {
                let _a = p("fixture.rs:1479:16 FlY::fl_m");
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
    let _a = p("fixture.rs:1498:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1509:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1518:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1527:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1535:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1541:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1545:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1563:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1571:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1580:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1588:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1594:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1598:12 FlY::fl_m");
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
    let _a = p("fixture.rs:1616:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1621:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1630:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1639:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1647:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1653:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("fixture.rs:1657:12 FlY::fl_m");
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

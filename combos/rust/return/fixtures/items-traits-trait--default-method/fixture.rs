use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:17:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:25:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:33:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:44:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:51:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:58:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:64:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:72:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:80:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    r
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:91:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:94:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:99:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:107:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:115:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:136:8 CtxImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:141:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:149:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:157:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:169:8 flow_receiver_iface");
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
        let _a = p("fixture.rs:182:8 CtxBoxE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:187:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:195:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:203:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        self.f = r;
    }
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:215:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:224:8 ctx_elem_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:229:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:237:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:245:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:256:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:264:8 ctx_out_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:269:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:277:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:285:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:296:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:305:8 ctx_call_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:310:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:318:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:326:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:337:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:344:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:351:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:357:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:365:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:373:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:384:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:387:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:392:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:400:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:408:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:429:8 CtxImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:434:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:442:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:450:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:462:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:475:8 CtxBoxC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:480:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:488:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:496:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:508:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:517:8 ctx_elem_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:522:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:530:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:538:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:549:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:557:8 ctx_out_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:562:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:570:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:578:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:589:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

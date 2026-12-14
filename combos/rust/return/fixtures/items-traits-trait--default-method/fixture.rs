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
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:19:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:25:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:33:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:41:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:52:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:59:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:66:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:71:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:77:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:85:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:93:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    r
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:104:8 flow_receiver_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:111:8 flow_receiver_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:118:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:121:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:125:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:131:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:139:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:147:16 FlCell::fl_v");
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
        let _a = p("fixture.rs:168:8 CtxImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:172:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:178:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:186:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:194:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:206:8 flow_receiver_iface");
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
        let _a = p("fixture.rs:219:8 CtxBoxE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:223:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:229:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:237:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:245:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:257:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:266:8 ctx_elem_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:270:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:276:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:284:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:292:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:303:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:311:8 ctx_out_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:315:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:321:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:329:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:337:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:348:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:357:8 ctx_call_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:361:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:367:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:375:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:383:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:394:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:401:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:408:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:413:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:419:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:427:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:435:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:446:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:453:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:460:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:463:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:467:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:473:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:481:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:489:16 FlCell::fl_v");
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
        let _a = p("fixture.rs:510:8 CtxImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:514:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:520:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:528:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:536:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:548:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:561:8 CtxBoxC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:565:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:571:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:579:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:587:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:599:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:608:8 ctx_elem_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:612:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:618:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:626:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:634:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:645:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:653:8 ctx_out_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:657:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:663:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:671:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:679:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:690:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_receiver_bound() {
    let _a = p("fixture.rs:699:8 flow_receiver_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:706:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:718:8 CtxBoundImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:722:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:728:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:736:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:744:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
    }
}

pub fn flow_receiver_impl_arg() {
    let _a = p("fixture.rs:756:8 flow_receiver_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:763:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:775:8 CtxImplArgImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:779:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:785:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:793:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:801:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
    }
}

pub fn flow_receiver_impl_ret() {
    let _a = p("fixture.rs:813:8 flow_receiver_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:821:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:833:8 CtxMakeImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:837:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:843:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:851:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:859:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
    }
}

pub fn flow_receiver_bound_dyn() {
    let _a = p("fixture.rs:871:8 flow_receiver_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:878:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:890:8 CtxDynImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:894:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:900:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:908:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:916:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:928:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:935:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:947:8 CtxBoundImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:951:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:957:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:965:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:973:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:985:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:992:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1004:8 CtxImplArgImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1008:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1014:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1022:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1030:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1042:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1050:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1062:8 CtxMakeImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1066:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1072:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1080:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1088:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1100:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1107:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1119:8 CtxDynImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1123:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1129:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1137:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1145:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    }
}

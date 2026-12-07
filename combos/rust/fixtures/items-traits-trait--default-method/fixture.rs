use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:20:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:28:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:36:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:47:8 flow_receiver_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:53:8 flow_receiver_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:59:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:65:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:73:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:81:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:92:8 flow_receiver_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:98:8 flow_receiver_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:104:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:107:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:112:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:120:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:128:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:148:8 CtxImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:153:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:161:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:169:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:181:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:192:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:201:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:209:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:217:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:228:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:236:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:244:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:252:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:263:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:268:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:277:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:285:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:293:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:304:8 ctx_call_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:309:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:317:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:325:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:336:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:342:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:348:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:354:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:362:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:370:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:381:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:387:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:393:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:396:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:401:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:409:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:417:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:437:8 CtxImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:442:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:450:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:458:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:470:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:481:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:490:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:498:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:506:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:517:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:525:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:533:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:541:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:552:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:557:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:566:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:574:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:582:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

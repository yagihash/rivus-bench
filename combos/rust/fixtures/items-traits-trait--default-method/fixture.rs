use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:52:8 flow_receiver_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:58:8 flow_receiver_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:64:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:69:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:75:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:83:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:91:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_file() {
    let _a = p("fixture.rs:102:8 flow_receiver_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_receiver_pkg() {
    let _a = p("fixture.rs:108:8 flow_receiver_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:114:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:117:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:121:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:127:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:135:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:143:16 FlCell::fl_v");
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
        let _a = p("fixture.rs:163:8 CtxImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:167:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:173:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:181:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:189:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:201:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:212:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:220:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:226:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:234:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:242:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:253:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:260:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:266:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:274:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:282:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:293:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:298:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:306:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:312:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:320:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:328:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:339:8 ctx_call_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:343:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:349:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:357:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:365:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:376:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:382:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:388:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:393:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:399:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:407:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:415:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:426:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:432:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:438:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:441:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:445:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:451:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:459:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:467:16 FlCell::fl_v");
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
        let _a = p("fixture.rs:487:8 CtxImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:491:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:497:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:505:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:513:16 FlCell::fl_v");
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
    let _a = p("fixture.rs:525:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:536:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:544:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:550:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:558:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:566:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:577:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:584:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:590:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:598:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:606:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:617:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:622:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:630:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:636:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:644:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:652:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:663:8 ctx_call_se");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:667:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:673:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:681:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:689:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn flow_receiver_string_call() {
    let _a = p("fixture.rs:700:8 flow_receiver_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_receiver_string_generic() {
    let _a = p("fixture.rs:706:8 flow_receiver_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:712:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:717:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:723:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:731:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:739:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn flow_receiver_string_file() {
    let _a = p("fixture.rs:750:8 flow_receiver_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_receiver_string_pkg() {
    let _a = p("fixture.rs:756:8 flow_receiver_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_receiver_string_closure() {
    let _a = p("fixture.rs:762:8 flow_receiver_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:765:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:769:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:775:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:783:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:791:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:811:8 CtxImplSE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:815:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:821:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:829:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:837:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn flow_receiver_string_iface() {
    let _a = p("fixture.rs:849:8 flow_receiver_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_receiver_string_field() {
    let _a = p("fixture.rs:860:8 flow_receiver_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:868:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:874:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:882:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:890:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn flow_receiver_string_elem() {
    let _a = p("fixture.rs:901:8 flow_receiver_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:908:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:914:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:922:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:930:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:941:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_string_ref() {
    let _a = p("fixture.rs:946:8 flow_receiver_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:954:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:960:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:968:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:976:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:987:8 ctx_call_sc");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:991:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:997:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:1005:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1013:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1024:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1030:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1036:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1041:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1047:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:1055:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1063:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1074:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1080:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1086:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1089:18 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1093:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1099:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1107:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1115:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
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
        let _a = p("fixture.rs:1135:8 CtxImplSC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1139:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1145:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1153:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1161:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1173:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1184:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1192:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1198:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:1206:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1214:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1225:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1232:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1238:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:1246:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1254:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1265:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1270:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1278:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1284:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("fixture.rs:1292:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("fixture.rs:1300:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

pub fn flow_receiver_bound() {
    let _a = p("fixture.rs:1311:8 flow_receiver_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1317:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1329:8 CtxBoundImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1333:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1339:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1347:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1355:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn flow_receiver_impl_arg() {
    let _a = p("fixture.rs:1367:8 flow_receiver_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1373:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1385:8 CtxImplArgImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1389:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1395:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1403:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1411:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn flow_receiver_impl_ret() {
    let _a = p("fixture.rs:1423:8 flow_receiver_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1430:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1442:8 CtxMakeImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1446:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1452:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1460:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1468:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn flow_receiver_bound_dyn() {
    let _a = p("fixture.rs:1480:8 flow_receiver_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1486:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1498:8 CtxDynImplE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1502:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1508:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1516:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1524:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1536:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1542:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1554:8 CtxBoundImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1558:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1564:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1572:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1580:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1592:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1598:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1610:8 CtxImplArgImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1614:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1620:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1628:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1636:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1648:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1655:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1667:8 CtxMakeImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1671:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1677:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1685:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1693:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1705:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1711:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1723:8 CtxDynImplC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1727:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1733:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1741:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1749:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        sink(r);
    }
}

pub fn flow_receiver_string_bound() {
    let _a = p("fixture.rs:1761:8 flow_receiver_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1767:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1779:8 CtxBoundImplSE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1783:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1789:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1797:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1805:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn flow_receiver_string_impl_arg() {
    let _a = p("fixture.rs:1817:8 flow_receiver_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1823:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1835:8 CtxImplArgImplSE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1839:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1845:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1853:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1861:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn flow_receiver_string_impl_ret() {
    let _a = p("fixture.rs:1873:8 flow_receiver_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1880:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1892:8 CtxMakeImplSE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1896:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1902:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1910:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1918:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn flow_receiver_string_bound_dyn() {
    let _a = p("fixture.rs:1930:8 flow_receiver_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1936:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1948:8 CtxDynImplSE::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1952:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1958:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:1966:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:1974:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1986:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1992:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2004:8 CtxBoundImplSC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2008:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2014:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:2022:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2030:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2042:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2048:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2060:8 CtxImplArgImplSC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2064:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2070:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:2078:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2086:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2098:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2105:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2117:8 CtxMakeImplSC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2121:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2127:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:2135:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2143:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2155:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2161:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2173:8 CtxDynImplSC::run");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2177:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2183:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:2191:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:2199:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_twice();
        sink_string(r);
    }
}

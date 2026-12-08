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
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:19:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:25:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:34:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    r
}

pub fn flow_new_sum_call() {
    let _a = p("fixture.rs:47:8 flow_new_sum_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_new_sum_generic() {
    let _a = p("fixture.rs:54:8 flow_new_sum_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:61:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:66:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:72:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:81:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    r
}

pub fn flow_new_sum_file() {
    let _a = p("fixture.rs:94:8 flow_new_sum_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_new_sum_pkg() {
    let _a = p("fixture.rs:101:8 flow_new_sum_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_new_sum_closure() {
    let _a = p("fixture.rs:108:8 flow_new_sum_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:111:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:115:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:121:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:130:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = ctx_src;
        let c = FlCell::fl_new(a);
        let u: i64 = 20;
        let r = c.fl_sum();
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
        let _a = p("fixture.rs:153:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:157:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:163:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:172:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = ctx_src;
        let c = FlCell::fl_new(a);
        let u: i64 = 20;
        let r = c.fl_sum();
        r
    }
}

pub fn flow_new_sum_iface() {
    let _a = p("fixture.rs:186:8 flow_new_sum_iface");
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
        let _a = p("fixture.rs:199:8 CtxBoxE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:203:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:209:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:218:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = ctx_src;
        let c = FlCell::fl_new(a);
        let u: i64 = 20;
        let r = c.fl_sum();
        self.f = r;
    }
}

pub fn flow_new_sum_field() {
    let _a = p("fixture.rs:232:8 flow_new_sum_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:241:8 ctx_elem_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:245:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:251:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:260:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    [r]
}

pub fn flow_new_sum_elem() {
    let _a = p("fixture.rs:273:8 flow_new_sum_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:281:8 ctx_out_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:285:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:291:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:300:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    *ctx_o = r;
}

pub fn flow_new_sum_ref() {
    let _a = p("fixture.rs:313:8 flow_new_sum_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:322:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:326:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:332:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:341:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:354:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:361:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:368:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:373:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:379:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:388:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:401:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:408:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:415:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:418:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:422:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:428:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:437:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = 10;
        let c = FlCell::fl_new(a);
        let u: i64 = ctx_src;
        let r = c.fl_sum();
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
        let _a = p("fixture.rs:460:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:464:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:470:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:479:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = 10;
        let c = FlCell::fl_new(a);
        let u: i64 = ctx_src;
        let r = c.fl_sum();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:493:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:506:8 CtxBoxC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:510:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:516:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:525:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = 10;
        let c = FlCell::fl_new(a);
        let u: i64 = ctx_src;
        let r = c.fl_sum();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:539:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:548:8 ctx_elem_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:552:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:558:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:567:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:580:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:588:8 ctx_out_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:592:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:598:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:607:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:620:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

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

pub fn flow_new_sum_bound() {
    let _a = p("fixture.rs:629:8 flow_new_sum_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:636:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:648:8 CtxBoundImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:652:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:658:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:667:16 FlCell::fl_sum");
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

pub fn flow_new_sum_impl_arg() {
    let _a = p("fixture.rs:681:8 flow_new_sum_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:688:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:700:8 CtxImplArgImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:704:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:710:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:719:16 FlCell::fl_sum");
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

pub fn flow_new_sum_impl_ret() {
    let _a = p("fixture.rs:733:8 flow_new_sum_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:741:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:753:8 CtxMakeImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:757:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:763:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:772:16 FlCell::fl_sum");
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

pub fn flow_new_sum_bound_dyn() {
    let _a = p("fixture.rs:786:8 flow_new_sum_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:793:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:805:8 CtxDynImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:809:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:815:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:824:16 FlCell::fl_sum");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:838:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:845:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:857:8 CtxBoundImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:861:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:867:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:876:16 FlCell::fl_sum");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:890:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:897:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:909:8 CtxImplArgImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:913:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:919:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:928:16 FlCell::fl_sum");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:942:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:950:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:962:8 CtxMakeImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:966:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:972:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:981:16 FlCell::fl_sum");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:995:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1002:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1014:8 CtxDynImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1018:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1024:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:1033:16 FlCell::fl_sum");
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

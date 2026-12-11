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
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:38:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:45:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:50:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn flow_call_call() {
    let _a = p("fixture.rs:61:8 flow_call_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_call_generic() {
    let _a = p("fixture.rs:68:8 flow_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:75:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:80:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:86:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:99:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:106:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:111:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn flow_call_file() {
    let _a = p("fixture.rs:122:8 flow_call_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_call_pkg() {
    let _a = p("fixture.rs:129:8 flow_call_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_call_closure() {
    let _a = p("fixture.rs:136:8 flow_call_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:139:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:143:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:149:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:162:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:169:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:174:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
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
        let _a = p("fixture.rs:195:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:199:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:205:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:218:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:225:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:230:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn flow_call_iface() {
    let _a = p("fixture.rs:242:8 flow_call_iface");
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
        let _a = p("fixture.rs:255:8 CtxBoxE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:259:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:265:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:278:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:285:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:290:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        self.f = r;
    }
}

pub fn flow_call_field() {
    let _a = p("fixture.rs:302:8 flow_call_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:311:8 ctx_elem_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:315:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:321:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:334:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:341:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:346:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    [r]
}

pub fn flow_call_elem() {
    let _a = p("fixture.rs:357:8 flow_call_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:365:8 ctx_out_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:369:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:375:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:388:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:395:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:400:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    *ctx_o = r;
}

pub fn flow_call_ref() {
    let _a = p("fixture.rs:411:8 flow_call_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:420:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:424:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:430:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:443:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:450:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:455:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:466:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:473:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:480:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:485:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:491:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:504:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:511:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:516:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:527:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:534:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:541:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:544:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:548:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:554:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:567:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:574:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:579:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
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
        let _a = p("fixture.rs:600:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:604:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:610:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:623:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:630:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:635:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:647:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:660:8 CtxBoxC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:664:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:670:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:683:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:690:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:695:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:707:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:716:8 ctx_elem_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:720:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:726:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:739:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:746:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:751:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:762:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:770:8 ctx_out_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:774:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:780:12 acc");
            format!("{}{}", self, v)
        }
    }
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:793:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:800:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:805:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:816:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_call_bound() {
    let _a = p("fixture.rs:825:8 flow_call_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:832:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:844:8 CtxBoundImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:848:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:854:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:867:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:874:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:879:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn flow_call_impl_arg() {
    let _a = p("fixture.rs:891:8 flow_call_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:898:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:910:8 CtxImplArgImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:914:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:920:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:933:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:940:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:945:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn flow_call_impl_ret() {
    let _a = p("fixture.rs:957:8 flow_call_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:965:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:977:8 CtxMakeImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:981:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:987:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1000:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1007:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1012:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn flow_call_bound_dyn() {
    let _a = p("fixture.rs:1024:8 flow_call_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1031:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1043:8 CtxDynImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1047:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1053:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1066:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1073:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1078:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1090:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1097:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1109:8 CtxBoundImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1113:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1119:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1132:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1139:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1144:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1156:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1163:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1175:8 CtxImplArgImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1179:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1185:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1198:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1205:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1210:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1222:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1230:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1242:8 CtxMakeImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1246:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1252:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1265:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1272:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1277:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1289:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1296:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1308:8 CtxDynImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1312:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1318:16 acc");
                format!("{}{}", self, v)
            }
        }
        trait FlN {
            type Out;
            fn fl_n(&self) -> Self::Out;
        }
        struct FlDog<V> { v: V }
        struct FlCat<V> { v: V }
        impl<V: Acc + Clone> FlN for FlDog<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1331:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:1338:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:1343:12 fl_mix");
            let _n = N;
            x.fl_n()
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = fl_mix::<FlDog<i64>, 2>(&dog);
        r
    }
}

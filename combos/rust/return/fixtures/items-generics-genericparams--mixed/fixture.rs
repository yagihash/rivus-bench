use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:16:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:22:12 acc");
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
            let _a = p("fixture.rs:35:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:42:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:47:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn flow_call_call() {
    let _a = p("fixture.rs:58:8 flow_call_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_call_generic() {
    let _a = p("fixture.rs:65:8 flow_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:72:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:77:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:83:12 acc");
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
            let _a = p("fixture.rs:96:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:103:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:108:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn flow_call_closure() {
    let _a = p("fixture.rs:119:8 flow_call_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:122:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:126:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:132:16 acc");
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
                let _a = p("fixture.rs:145:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:152:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:157:12 fl_mix");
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
        let _a = p("fixture.rs:178:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:182:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:188:16 acc");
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
                let _a = p("fixture.rs:201:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:208:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:213:12 fl_mix");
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
    let _a = p("fixture.rs:225:8 flow_call_iface");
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
        let _a = p("fixture.rs:238:8 CtxBoxE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:242:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:248:16 acc");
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
                let _a = p("fixture.rs:261:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:268:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:273:12 fl_mix");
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
    let _a = p("fixture.rs:285:8 flow_call_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:294:8 ctx_elem_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:298:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:304:12 acc");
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
            let _a = p("fixture.rs:317:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:324:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:329:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    [r]
}

pub fn flow_call_elem() {
    let _a = p("fixture.rs:340:8 flow_call_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:348:8 ctx_out_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:352:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:358:12 acc");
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
            let _a = p("fixture.rs:371:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:378:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:383:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    *ctx_o = r;
}

pub fn flow_call_ref() {
    let _a = p("fixture.rs:394:8 flow_call_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:403:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:407:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:413:12 acc");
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
            let _a = p("fixture.rs:426:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:433:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:438:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:449:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:456:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:463:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:468:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:474:12 acc");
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
            let _a = p("fixture.rs:487:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:494:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:499:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:510:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:513:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:517:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:523:16 acc");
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
                let _a = p("fixture.rs:536:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:543:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:548:12 fl_mix");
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
        let _a = p("fixture.rs:569:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:573:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:579:16 acc");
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
                let _a = p("fixture.rs:592:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:599:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:604:12 fl_mix");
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
    let _a = p("fixture.rs:616:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:629:8 CtxBoxC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:633:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:639:16 acc");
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
                let _a = p("fixture.rs:652:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:659:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
            let _a = p("fixture.rs:664:12 fl_mix");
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
    let _a = p("fixture.rs:676:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:685:8 ctx_elem_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:689:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:695:12 acc");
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
            let _a = p("fixture.rs:708:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:715:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:720:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:731:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:739:8 ctx_out_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:743:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:749:12 acc");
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
            let _a = p("fixture.rs:762:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:769:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("fixture.rs:774:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:785:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

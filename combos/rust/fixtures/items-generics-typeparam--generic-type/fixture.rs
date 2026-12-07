use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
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
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:51:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn flow_dog_impl_call() {
    let _a = p("fixture.rs:70:8 flow_dog_impl_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dog_impl_generic() {
    let _a = p("fixture.rs:76:8 flow_dog_impl_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:82:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:87:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:93:12 acc");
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
            let _a = p("fixture.rs:106:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:113:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:122:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn flow_dog_impl_closure() {
    let _a = p("fixture.rs:141:8 flow_dog_impl_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:144:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:148:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:154:16 acc");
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
                let _a = p("fixture.rs:167:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:174:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:183:16 FlWrap::fl_get");
                self.t.fl_n()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            let w = FlWrap { t: dog };
            r = w.fl_get();
        } else {
            let w = FlWrap { t: cat };
            r = w.fl_get();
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
        let _a = p("fixture.rs:211:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:215:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:221:16 acc");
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
                let _a = p("fixture.rs:234:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:241:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:250:16 FlWrap::fl_get");
                self.t.fl_n()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: 20 };
        let u: i64 = 30;
        let r;
        if crate::rt::d() {
            let w = FlWrap { t: dog };
            r = w.fl_get();
        } else {
            let w = FlWrap { t: cat };
            r = w.fl_get();
        }
        sink(r);
    }
}

pub fn flow_dog_impl_iface() {
    let _a = p("fixture.rs:270:8 flow_dog_impl_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dog_impl_field() {
    let _a = p("fixture.rs:281:8 flow_dog_impl_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:289:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:295:12 acc");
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
            let _a = p("fixture.rs:308:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:315:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:324:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn flow_dog_impl_elem() {
    let _a = p("fixture.rs:343:8 flow_dog_impl_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:350:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:356:12 acc");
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
            let _a = p("fixture.rs:369:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:376:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:385:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:404:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dog_impl_ref() {
    let _a = p("fixture.rs:409:8 flow_dog_impl_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:417:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:423:12 acc");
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
            let _a = p("fixture.rs:436:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:443:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:452:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:471:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:475:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:481:12 acc");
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
            let _a = p("fixture.rs:494:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:501:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:510:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:529:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:535:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:541:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:546:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:552:12 acc");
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
            let _a = p("fixture.rs:565:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:572:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:581:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:600:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:603:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:607:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:613:16 acc");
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
                let _a = p("fixture.rs:626:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:633:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:642:16 FlWrap::fl_get");
                self.t.fl_n()
            }
        }
        let dog = FlDog { v: 10 };
        let cat = FlCat { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            let w = FlWrap { t: dog };
            r = w.fl_get();
        } else {
            let w = FlWrap { t: cat };
            r = w.fl_get();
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
        let _a = p("fixture.rs:670:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:674:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:680:16 acc");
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
                let _a = p("fixture.rs:693:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:700:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:709:16 FlWrap::fl_get");
                self.t.fl_n()
            }
        }
        let dog = FlDog { v: 10 };
        let cat = FlCat { v: 20 };
        let u: i64 = ctx_src;
        let r;
        if crate::rt::d() {
            let w = FlWrap { t: dog };
            r = w.fl_get();
        } else {
            let w = FlWrap { t: cat };
            r = w.fl_get();
        }
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:729:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:740:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:748:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:754:12 acc");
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
            let _a = p("fixture.rs:767:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:774:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:783:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:802:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:809:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:815:12 acc");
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
            let _a = p("fixture.rs:828:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:835:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:844:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:863:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:868:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:876:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:882:12 acc");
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
            let _a = p("fixture.rs:895:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:902:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:911:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink(r);
}

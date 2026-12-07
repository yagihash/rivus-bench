use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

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
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn flow_field_call() {
    let _a = p("fixture.rs:57:8 flow_field_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_field_generic() {
    let _a = p("fixture.rs:63:8 flow_field_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:69:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:74:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:80:12 acc");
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
            let _a = p("fixture.rs:93:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:100:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn flow_field_closure() {
    let _a = p("fixture.rs:115:8 flow_field_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:118:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:122:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:128:16 acc");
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
                let _a = p("fixture.rs:141:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:148:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlHolder<V, T = FlDog<V>> {
            t: T,
            p: std::marker::PhantomData<V>,
        }
        let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
        let u: i64 = 20;
        let r = h.t.fl_n();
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
        let _a = p("fixture.rs:172:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:176:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:182:16 acc");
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
                let _a = p("fixture.rs:195:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:202:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlHolder<V, T = FlDog<V>> {
            t: T,
            p: std::marker::PhantomData<V>,
        }
        let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
        let u: i64 = 20;
        let r = h.t.fl_n();
        sink(r);
    }
}

pub fn flow_field_iface() {
    let _a = p("fixture.rs:218:8 flow_field_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_field_field() {
    let _a = p("fixture.rs:229:8 flow_field_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:237:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:243:12 acc");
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
            let _a = p("fixture.rs:256:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:263:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn flow_field_elem() {
    let _a = p("fixture.rs:278:8 flow_field_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
    trait FlN {
        type Out;
        fn fl_n(&self) -> Self::Out;
    }
    struct FlDog<V> { v: V }
    struct FlCat<V> { v: V }
    impl<V: Acc + Clone> FlN for FlDog<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:304:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:311:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:326:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_field_ref() {
    let _a = p("fixture.rs:331:8 flow_field_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:339:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:345:12 acc");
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
            let _a = p("fixture.rs:358:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:365:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: i64 = 20;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:380:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:384:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:390:12 acc");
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
            let _a = p("fixture.rs:403:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:410:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = ctx_src;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:425:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:431:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:437:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:442:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:448:12 acc");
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
            let _a = p("fixture.rs:461:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:468:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = ctx_src;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:483:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:486:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:490:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:496:16 acc");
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
                let _a = p("fixture.rs:509:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:516:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlHolder<V, T = FlDog<V>> {
            t: T,
            p: std::marker::PhantomData<V>,
        }
        let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
        let u: i64 = ctx_src;
        let r = h.t.fl_n();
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
        let _a = p("fixture.rs:540:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:544:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:550:16 acc");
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
                let _a = p("fixture.rs:563:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:570:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlHolder<V, T = FlDog<V>> {
            t: T,
            p: std::marker::PhantomData<V>,
        }
        let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
        let u: i64 = ctx_src;
        let r = h.t.fl_n();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:586:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:597:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:605:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:611:12 acc");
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
            let _a = p("fixture.rs:624:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:631:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = ctx_src;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:646:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:653:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:659:12 acc");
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
            let _a = p("fixture.rs:672:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:679:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = ctx_src;
    let r = h.t.fl_n();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:694:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:699:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:707:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:713:12 acc");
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
            let _a = p("fixture.rs:726:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:733:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<i64> = FlHolder { t: FlDog { v: 10 }, p: std::marker::PhantomData };
    let u: i64 = ctx_src;
    let r = h.t.fl_n();
    sink(r);
}

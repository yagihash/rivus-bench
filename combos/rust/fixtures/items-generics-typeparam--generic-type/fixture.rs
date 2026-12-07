use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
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
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:54:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:73:8 flow_dog_impl_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dog_impl_generic() {
    let _a = p("fixture.rs:79:8 flow_dog_impl_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:85:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:90:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:96:12 acc");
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
            let _a = p("fixture.rs:109:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:116:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:125:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_file() {
    let _a = p("fixture.rs:144:8 flow_dog_impl_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_dog_impl_pkg() {
    let _a = p("fixture.rs:150:8 flow_dog_impl_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_dog_impl_closure() {
    let _a = p("fixture.rs:156:8 flow_dog_impl_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:159:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:163:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:169:16 acc");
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
                let _a = p("fixture.rs:182:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:189:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:198:16 FlWrap::fl_get");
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
        let _a = p("fixture.rs:226:8 CtxImplE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:230:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:236:16 acc");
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
                let _a = p("fixture.rs:249:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:256:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:265:16 FlWrap::fl_get");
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
    let _a = p("fixture.rs:285:8 flow_dog_impl_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dog_impl_field() {
    let _a = p("fixture.rs:296:8 flow_dog_impl_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:304:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:310:12 acc");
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
            let _a = p("fixture.rs:323:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:330:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:339:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:358:8 flow_dog_impl_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:365:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:371:12 acc");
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
            let _a = p("fixture.rs:384:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:391:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:400:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:419:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dog_impl_ref() {
    let _a = p("fixture.rs:424:8 flow_dog_impl_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:432:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:438:12 acc");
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
            let _a = p("fixture.rs:451:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:458:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:467:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:486:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:490:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:496:12 acc");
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
            let _a = p("fixture.rs:509:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:516:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:525:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:544:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:550:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:556:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:561:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:567:12 acc");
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
            let _a = p("fixture.rs:580:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:587:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:596:12 FlWrap::fl_get");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:615:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:621:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:627:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:630:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:634:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:640:16 acc");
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
                let _a = p("fixture.rs:653:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:660:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:669:16 FlWrap::fl_get");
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
        let _a = p("fixture.rs:697:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:701:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:707:16 acc");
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
                let _a = p("fixture.rs:720:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<V: Acc + Clone> FlN for FlCat<V> {
            type Out = V;
            fn fl_n(&self) -> V {
                let _a = p("fixture.rs:727:16 FlCat::fl_n");
                self.v.acc(&self.v)
            }
        }
        struct FlWrap<T> {
            t: T,
        }
        impl<T: FlN> FlWrap<T> {
            fn fl_get(&self) -> T::Out {
                let _a = p("fixture.rs:736:16 FlWrap::fl_get");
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
    let _a = p("fixture.rs:756:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:767:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:775:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:781:12 acc");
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
            let _a = p("fixture.rs:794:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:801:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:810:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:829:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:836:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:842:12 acc");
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
            let _a = p("fixture.rs:855:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:862:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:871:12 FlWrap::fl_get");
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
    let _a = p("fixture.rs:890:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:895:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:903:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:909:12 acc");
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
            let _a = p("fixture.rs:922:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:929:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:938:12 FlWrap::fl_get");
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

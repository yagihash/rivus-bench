#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:10:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:16:12 acc");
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
            let _a = p("lib/src/lib.rs:29:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("lib/src/lib.rs:36:12 FlCat::fl_n");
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

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:55:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:61:12 acc");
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
            let _a = p("lib/src/lib.rs:74:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("lib/src/lib.rs:81:12 FlCat::fl_n");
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

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:96:8 ctx_xmod_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:100:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:106:12 acc");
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
            let _a = p("lib/src/lib.rs:119:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("lib/src/lib.rs:126:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<String> = FlHolder { t: FlDog { v: ctx_src }, p: std::marker::PhantomData };
    let u: String = "c20".to_string();
    let r = h.t.fl_n();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:141:8 ctx_xmod_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:145:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:151:12 acc");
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
            let _a = p("lib/src/lib.rs:164:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("lib/src/lib.rs:171:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlHolder<V, T = FlDog<V>> {
        t: T,
        p: std::marker::PhantomData<V>,
    }
    let h: FlHolder<String> = FlHolder { t: FlDog { v: "c10".to_string() }, p: std::marker::PhantomData };
    let u: String = ctx_src;
    let r = h.t.fl_n();
    sink_string(r);
}

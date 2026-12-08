use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:7:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:13:12 acc");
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
            let _a = p("carrier.rs:26:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:33:12 FlCat::fl_n");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:48:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:52:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:58:12 acc");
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
            let _a = p("carrier.rs:71:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:78:12 FlCat::fl_n");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:93:8 ctx_file_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:97:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:103:12 acc");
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
            let _a = p("carrier.rs:116:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:123:12 FlCat::fl_n");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:138:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:142:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:148:12 acc");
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
            let _a = p("carrier.rs:161:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:168:12 FlCat::fl_n");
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

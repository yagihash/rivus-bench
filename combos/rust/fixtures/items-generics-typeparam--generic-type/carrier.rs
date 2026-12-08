use crate::rt::{p, d, sink, sink_string};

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
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("carrier.rs:42:12 FlWrap::fl_get");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:61:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:65:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:71:12 acc");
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
            let _a = p("carrier.rs:84:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:91:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("carrier.rs:100:12 FlWrap::fl_get");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:119:8 ctx_file_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:123:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:129:12 acc");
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
            let _a = p("carrier.rs:142:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:149:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("carrier.rs:158:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:177:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:181:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:187:12 acc");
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
            let _a = p("carrier.rs:200:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:207:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("carrier.rs:216:12 FlWrap::fl_get");
            self.t.fl_n()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        let w = FlWrap { t: dog };
        r = w.fl_get();
    } else {
        let w = FlWrap { t: cat };
        r = w.fl_get();
    }
    sink_string(r);
}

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
    fn fl_get<T: FlN>(x: &T) -> T::Out {
        let _a = p("carrier.rs:38:8 fl_get");
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:54:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:58:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:64:12 acc");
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
            let _a = p("carrier.rs:77:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:84:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_get<T: FlN>(x: &T) -> T::Out {
        let _a = p("carrier.rs:89:8 fl_get");
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:105:8 ctx_file_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:109:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:115:12 acc");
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
            let _a = p("carrier.rs:128:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:135:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_get<T: FlN>(x: &T) -> T::Out {
        let _a = p("carrier.rs:140:8 fl_get");
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:156:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:160:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:166:12 acc");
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
            let _a = p("carrier.rs:179:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:186:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_get<T: FlN>(x: &T) -> T::Out {
        let _a = p("carrier.rs:191:8 fl_get");
        x.fl_n()
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = fl_get(&dog);
    } else {
        r = fl_get(&cat);
    }
    sink_string(r);
}

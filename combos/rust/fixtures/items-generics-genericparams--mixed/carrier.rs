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
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("carrier.rs:38:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: i64 = 20;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:49:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:53:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:59:12 acc");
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
            let _a = p("carrier.rs:72:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:79:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("carrier.rs:84:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: 10 };
    let u: i64 = ctx_src;
    let r = fl_mix::<FlDog<i64>, 2>(&dog);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:95:8 ctx_file_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:99:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:105:12 acc");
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
            let _a = p("carrier.rs:118:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:125:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("carrier.rs:130:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: ctx_src };
    let u: String = "c20".to_string();
    let r = fl_mix::<FlDog<String>, 2>(&dog);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:141:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:145:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:151:12 acc");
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
            let _a = p("carrier.rs:164:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("carrier.rs:171:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    fn fl_mix<'a, T: FlN, const N: usize>(x: &'a T) -> T::Out {
        let _a = p("carrier.rs:176:8 fl_mix");
        let _n = N;
        x.fl_n()
    }
    let dog = FlDog { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = fl_mix::<FlDog<String>, 2>(&dog);
    sink_string(r);
}

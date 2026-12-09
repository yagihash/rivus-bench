use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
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

pub fn flow_dog_impl_thread() {
    let _a = p("fixture.rs:70:8 flow_dog_impl_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:73:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:81:8 ctx_mpsc_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:85:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:91:12 acc");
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
            let _a = p("fixture.rs:104:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:111:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:120:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_mpsc() {
    let _a = p("fixture.rs:139:8 flow_dog_impl_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:145:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:157:8 ctx_scope_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:161:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:167:12 acc");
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
            let _a = p("fixture.rs:180:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:187:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:196:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_scope() {
    let _a = p("fixture.rs:215:8 flow_dog_impl_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:218:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:220:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:229:8 ctx_thread_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:233:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:239:12 acc");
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
            let _a = p("fixture.rs:252:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:259:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:268:12 FlWrap::fl_get");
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

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:287:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:290:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:298:8 ctx_mpsc_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:302:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:308:12 acc");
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
            let _a = p("fixture.rs:321:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:328:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:337:12 FlWrap::fl_get");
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

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:356:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:362:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:374:8 ctx_scope_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:378:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:384:12 acc");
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
            let _a = p("fixture.rs:397:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:404:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:413:12 FlWrap::fl_get");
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

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:432:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:435:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:437:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:446:8 ctx_thread_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:450:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:456:12 acc");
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
            let _a = p("fixture.rs:469:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:476:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:485:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_string_thread() {
    let _a = p("fixture.rs:504:8 flow_dog_impl_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:507:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:515:8 ctx_mpsc_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:519:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:525:12 acc");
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
            let _a = p("fixture.rs:538:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:545:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:554:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_string_mpsc() {
    let _a = p("fixture.rs:573:8 flow_dog_impl_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:579:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:591:8 ctx_scope_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:595:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:601:12 acc");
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
            let _a = p("fixture.rs:614:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:621:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:630:12 FlWrap::fl_get");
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

pub fn flow_dog_impl_string_scope() {
    let _a = p("fixture.rs:649:8 flow_dog_impl_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:652:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:654:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:663:8 ctx_thread_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:667:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:673:12 acc");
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
            let _a = p("fixture.rs:686:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:693:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:702:12 FlWrap::fl_get");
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

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:721:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:724:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:732:8 ctx_mpsc_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:736:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:742:12 acc");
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
            let _a = p("fixture.rs:755:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:762:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:771:12 FlWrap::fl_get");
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

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:790:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:796:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:808:8 ctx_scope_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:812:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:818:12 acc");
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
            let _a = p("fixture.rs:831:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<V: Acc + Clone> FlN for FlCat<V> {
        type Out = V;
        fn fl_n(&self) -> V {
            let _a = p("fixture.rs:838:12 FlCat::fl_n");
            self.v.acc(&self.v)
        }
    }
    struct FlWrap<T> {
        t: T,
    }
    impl<T: FlN> FlWrap<T> {
        fn fl_get(&self) -> T::Out {
            let _a = p("fixture.rs:847:12 FlWrap::fl_get");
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

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:866:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:869:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:871:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

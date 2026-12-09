use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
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
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:31:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    r
}

pub fn flow_new_sum_thread() {
    let _a = p("fixture.rs:44:8 flow_new_sum_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:47:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:56:8 ctx_mpsc_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:60:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:66:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:75:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    r
}

pub fn flow_new_sum_mpsc() {
    let _a = p("fixture.rs:88:8 flow_new_sum_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:94:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:107:8 ctx_scope_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:111:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:117:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:126:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    r
}

pub fn flow_new_sum_scope() {
    let _a = p("fixture.rs:139:8 flow_new_sum_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:142:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:144:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:154:8 ctx_thread_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:158:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:164:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:173:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:186:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:189:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:198:8 ctx_mpsc_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:202:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:208:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:217:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:230:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:236:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:249:8 ctx_scope_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:253:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:259:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("fixture.rs:268:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:281:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:284:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:286:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

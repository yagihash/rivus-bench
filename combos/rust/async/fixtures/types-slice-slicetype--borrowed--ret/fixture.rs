use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:16:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:22:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn flow_elem_first_thread() {
    let _a = p("fixture.rs:38:8 flow_elem_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:41:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_mpsc_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:54:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:60:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn flow_elem_first_mpsc() {
    let _a = p("fixture.rs:76:8 flow_elem_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:82:36 closure");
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
    let _a = p("fixture.rs:95:8 ctx_scope_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:99:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:105:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn flow_elem_first_scope() {
    let _a = p("fixture.rs:121:8 flow_elem_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:124:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:126:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:136:8 ctx_thread_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:140:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:146:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:162:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:165:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:174:8 ctx_mpsc_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:178:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:184:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:200:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:36 closure");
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
    let _a = p("fixture.rs:219:8 ctx_scope_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:223:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:229:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:245:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:248:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:250:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

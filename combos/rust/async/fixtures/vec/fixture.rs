use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:18:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_thread() {
    let _a = p("fixture.rs:30:8 flow_vec_clone_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:33:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:41:8 ctx_mpsc_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:47:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_mpsc() {
    let _a = p("fixture.rs:59:8 flow_vec_clone_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:65:36 closure");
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
    let _a = p("fixture.rs:77:8 ctx_scope_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:83:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_scope() {
    let _a = p("fixture.rs:95:8 flow_vec_clone_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:98:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:100:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:109:8 ctx_thread_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:115:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:127:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:130:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:138:8 ctx_mpsc_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:144:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:156:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:162:36 closure");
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
    let _a = p("fixture.rs:174:8 ctx_scope_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:180:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:192:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:195:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:197:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:206:8 ctx_thread_se");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:212:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_thread() {
    let _a = p("fixture.rs:224:8 flow_vec_clone_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:227:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:235:8 ctx_mpsc_se");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:241:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_mpsc() {
    let _a = p("fixture.rs:253:8 flow_vec_clone_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:259:36 closure");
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
    let _a = p("fixture.rs:271:8 ctx_scope_se");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:277:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_scope() {
    let _a = p("fixture.rs:289:8 flow_vec_clone_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:292:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:294:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:303:8 ctx_thread_sc");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:309:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:321:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:324:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:332:8 ctx_mpsc_sc");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:338:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:350:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:356:36 closure");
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
    let _a = p("fixture.rs:368:8 ctx_scope_sc");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:374:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:386:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:389:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:391:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

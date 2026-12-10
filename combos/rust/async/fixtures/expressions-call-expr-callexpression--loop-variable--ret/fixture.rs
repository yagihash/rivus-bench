use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:15:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:30:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:33:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_mpsc_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:45:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:60:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:66:36 closure");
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
    let _a = p("fixture.rs:79:8 ctx_scope_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:82:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:97:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:100:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:102:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:112:8 ctx_thread_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:115:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:130:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:133:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:142:8 ctx_mpsc_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:145:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:160:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:166:36 closure");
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
    let _a = p("fixture.rs:179:8 ctx_scope_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:182:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:197:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:200:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:202:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

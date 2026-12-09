use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    x
}

pub fn flow_loop_body_thread() {
    let _a = p("fixture.rs:32:8 flow_loop_body_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:35:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:44:8 ctx_mpsc_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    x
}

pub fn flow_loop_body_mpsc() {
    let _a = p("fixture.rs:64:8 flow_loop_body_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:36 closure");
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
    let _a = p("fixture.rs:83:8 ctx_scope_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    x
}

pub fn flow_loop_body_scope() {
    let _a = p("fixture.rs:103:8 flow_loop_body_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:106:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:108:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:118:8 ctx_thread_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn flow_loop_exit_thread() {
    let _a = p("fixture.rs:138:8 flow_loop_exit_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:141:36 closure");
        ctx_thread_i(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:150:8 ctx_mpsc_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn flow_loop_exit_mpsc() {
    let _a = p("fixture.rs:170:8 flow_loop_exit_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:176:36 closure");
        let ctx_v = ctx_mpsc_i(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:189:8 ctx_scope_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn flow_loop_exit_scope() {
    let _a = p("fixture.rs:209:8 flow_loop_exit_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:212:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:214:29 closure");
            ctx_scope_i(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:224:8 ctx_thread_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:244:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:247:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:256:8 ctx_mpsc_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:276:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:282:36 closure");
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
    let _a = p("fixture.rs:295:8 ctx_scope_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    x
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:315:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:318:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:320:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

use crate::rt::{p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:14:8 ctx_thread_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn flow_asm_out_thread() {
    let _a = p("fixture.rs:36:8 flow_asm_out_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:39:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_mpsc_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn flow_asm_out_mpsc() {
    let _a = p("fixture.rs:70:8 flow_asm_out_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:76:36 closure");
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
    let _a = p("fixture.rs:89:8 ctx_scope_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn flow_asm_out_scope() {
    let _a = p("fixture.rs:111:8 flow_asm_out_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:114:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:116:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:126:8 ctx_thread_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:148:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:151:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:160:8 ctx_mpsc_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:182:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:188:36 closure");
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
    let _a = p("fixture.rs:201:8 ctx_scope_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, {a}",
                "add {o}, 1",
                a = in(reg) a,
                o = out(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = y as i64;
    }
    ctx_res
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:223:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:226:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:228:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

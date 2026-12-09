#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:8:8 ctx_xmod_e");
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let mut slot: u64 = 0;
        unsafe {
            asm!(
                "mov qword ptr [{p}], {v}",
                p = in(reg) &mut slot,
                v = in(reg) v,
                options(nostack),
            );
        }
        sink(slot as i64);
    }
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:27:8 ctx_xmod_c");
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let mut slot: u64 = 0;
        unsafe {
            asm!(
                "mov qword ptr [{p}], {v}",
                p = in(reg) &mut slot,
                v = in(reg) v,
                options(nostack),
            );
        }
        sink(slot as i64);
    }
}

#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_pkg_i(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:8:8 ctx_pkg_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let c: u64 = (ctx_src as u64) & 1;
        let w: u64 = 20 as u64;
        let mut hit: i64 = 0;
        unsafe {
            asm!(
                "test {c}, {c}",
                "jnz {l}",
                c = in(reg) c,
                l = label {
                    hit = 1;
                },
                options(nomem, nostack),
            );
        }
        ctx_res = hit;
    }
    ctx_res
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:32:8 ctx_pkg_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let c: u64 = (10 as u64) & 1;
        let w: u64 = ctx_src as u64;
        let mut hit: i64 = 0;
        unsafe {
            asm!(
                "test {c}, {c}",
                "jnz {l}",
                c = in(reg) c,
                l = label {
                    hit = 1;
                },
                options(nomem, nostack),
            );
        }
        ctx_res = hit;
    }
    ctx_res
}

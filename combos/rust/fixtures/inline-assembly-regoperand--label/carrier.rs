use crate::rt::{p, sink};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:5:8 ctx_file_i");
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
        sink(hit);
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:27:8 ctx_file_c");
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
        sink(hit);
    }
}

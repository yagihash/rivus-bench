use crate::rt::{p, sink};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:5:8 ctx_file_e");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        sink(b as i64);
    }
}

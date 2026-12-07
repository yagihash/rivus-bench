use crate::rt::{p, sink};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:5:8 ctx_file_e");
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        sink(x as i64);
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:22:8 ctx_file_c");
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        sink(x as i64);
    }
}

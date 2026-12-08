use crate::rt::{p};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:5:8 ctx_file_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = ctx_src as u64;
        let y: u64 = 20 as u64;
        let u: u64 = 30 as u64;
        unsafe {
            asm!(
                "add {x}, {y}",
                x = inlateout(reg) x,
                y = in(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:26:8 ctx_file_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let y: u64 = 20 as u64;
        let u: u64 = ctx_src as u64;
        unsafe {
            asm!(
                "add {x}, {y}",
                x = inlateout(reg) x,
                y = in(reg) y,
                options(nomem, nostack),
            );
        }
        ctx_res = x as i64;
    }
    ctx_res
}

use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// A register class lets the compiler pick the register: `reg` (any general purpose register), `reg_abcd` (one of rax, rbx, rcx, rdx),
// `reg_byte` (a general purpose register of 8 bits, used with a `u8`) and `xmm_reg` (a vector register, used with a float).
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut a: u64 = if d() { 5 } else { 7 };
        let mut b: u64 = 1;
        let mut c: u8 = 2;
        let mut f: f64 = 1.5;
        unsafe {
            asm!(
                "add {x}, 1",
                x = inout(reg) a,
                options(nomem, nostack),
            );
            asm!(
                "add {x}, 2",
                x = inout(reg_abcd) b,
                options(nomem, nostack),
            );
            asm!(
                "add {x}, 3",
                x = inout(reg_byte) c,
                options(nomem, nostack),
            );
            asm!(
                "addsd {x}, {x}",
                x = inout(xmm_reg) f,
                options(nomem, nostack),
            );
        }
        t(100 + a as i32);
        t(200 + b as i32);
        t(300 + c as i32);
        t(400 + f as i32);
    }
    t(9);
}

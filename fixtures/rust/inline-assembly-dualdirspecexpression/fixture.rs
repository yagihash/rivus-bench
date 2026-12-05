use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// `inout(reg) a` reads and writes the same place; `inout(reg) a => b` reads the value of `a` and writes the register to `b`, a place of its own.
pub fn fixture() {
    let _a = p("fixture.rs:7:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut a: u64 = if d() { 5 } else { 7 };
        let b: u64;
        unsafe {
            asm!(
                "add {r}, 1",
                r = inout(reg) a,
                options(nomem, nostack),
            );
            asm!(
                "add {r}, 10",
                r = inout(reg) a => b,
                options(nomem, nostack),
            );
        }
        t(100 + a as i32);
        t(200 + b as i32);
    }
    t(9);
}

use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// The direction says how a value goes between the Rust variable and the register. No flow truth here (stage 8): the marks show the values.
// `out(reg)`: the register is written by the block and its value goes to the variable after it; the register is never the one of an input
// (the block may write it before it has read every input).
pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = if d() { 5 } else { 7 };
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
        t(100 + y as i32);
    }
    t(9);
}

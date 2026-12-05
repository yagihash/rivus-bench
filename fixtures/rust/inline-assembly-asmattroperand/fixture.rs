use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An operand can have attributes, and the one that is allowed is `cfg`: an operand whose predicate is false is not there.
// Two blocks: the cfg on `options(..)`, and the more common one, on a register operand (the template uses `{y}` in both alternatives).
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "add {x}, 1",
                x = inout(reg) x,
                #[cfg(debug_assertions)]
                options(nomem),
                #[cfg(not(debug_assertions))]
                options(nostack),
            );
        }
        t(100 + x as i32);
        let mut z: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "add {z}, {y}",
                z = inout(reg) z,
                #[cfg(debug_assertions)]
                y = in(reg) 1u64,
                #[cfg(not(debug_assertions))]
                y = in(reg) 100u64,
            );
        }
        t(200 + z as i32);
    }
    t(9);
}

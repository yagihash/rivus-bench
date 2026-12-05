use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An option tells the compiler what the block does not do, or how the template is written; the run is the same as without it, except `noreturn`.
// `preserves_flags`: the block does not change the arithmetic flags (`lea` does not), so the compiler keeps them across it.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "lea {x}, [{x} + 1]",
                x = inout(reg) x,
                options(nomem, nostack, preserves_flags),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

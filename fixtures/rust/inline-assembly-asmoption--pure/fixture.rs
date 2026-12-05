use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An option tells the compiler what the block does not do, or how the template is written; the run is the same as without it, except `noreturn`.
// `pure`: the block has no side effect and its outputs depend only on its inputs, so the compiler may drop it or run it fewer times. It needs `nomem` or `readonly`, and an output.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = if d() { 5 } else { 7 };
        let y: u64;
        unsafe {
            asm!(
                "lea {o}, [{a} + 1]",
                a = in(reg) a,
                o = lateout(reg) y,
                options(pure, nomem),
            );
        }
        t(100 + y as i32);
    }
    t(9);
}

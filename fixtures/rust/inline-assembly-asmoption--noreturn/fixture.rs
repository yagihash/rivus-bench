use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An option tells the compiler what the block does not do, or how the template is written; the run is the same as without it, except `noreturn`.
// `noreturn`: the block never falls through; it is an expression of type `!`, and the code after it is not reached from it. The template
// leaves through a `label` operand, which here ends the run of `fixture`: `t(9)` runs only when `d()` kept the asm out of the run.
pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    if d() {
        unsafe {
            asm!(
                "jmp {l}",
                l = label {
                    t(2);
                    return;
                },
                options(noreturn),
            );
        }
    }
    t(9);
}

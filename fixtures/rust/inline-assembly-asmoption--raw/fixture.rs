use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An option tells the compiler what the block does not do, or how the template is written; the run is the same as without it, except `noreturn`.
// `raw`: the template is not a format string, so a `{` in it is a character of the assembly (here a comment) and no operand is named in it: the register is explicit.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "add rax, 1 # {not an operand}",
                inout("rax") x,
                options(nomem, nostack, raw),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

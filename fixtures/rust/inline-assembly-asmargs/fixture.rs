use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// The arguments of `asm!` in the order the grammar gives: the template strings first, then the operands (named after the positional ones), with a trailing comma.
pub fn fixture() {
    let _a = p("fixture.rs:7:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        let y: u64 = 3;
        unsafe {
            asm!(
                "add {x}, {0}",
                "add {x}, 1",
                in(reg) y,
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

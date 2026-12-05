use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// A value goes in and out through one register. No flow truth here (stage 8): the marks show the values.
// `inlateout(reg) x`: the same, but the register may be the one of an input, since it is written only after every input has been read.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        let y: u64 = 3;
        unsafe {
            asm!(
                "add {x}, {y}",
                x = inlateout(reg) x,
                y = in(reg) y,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

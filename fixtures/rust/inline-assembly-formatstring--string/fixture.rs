use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// A template string is one or more string literals, joined with newlines: each is a line of assembly.
pub fn fixture() {
    let _a = p("fixture.rs:7:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "add {x}, 1",
                "add {x}, 2",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// `label { .. }` is a Rust block that the asm block can jump to: an edge from the block to the statements in braces, and after them the
// run goes on after the `asm!`. `jnz` jumps when the input is not zero, so `d()` decides whether the block runs.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut hit = 0;
        let c: u64 = d() as u64;
        unsafe {
            asm!(
                "test {c}, {c}",
                "jnz {l}",
                c = in(reg) c,
                l = label {
                    hit = 1;
                    t(2);
                },
                options(nomem, nostack),
            );
        }
        t(3 + hit);
    }
    t(9);
}

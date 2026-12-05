use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// A template string can have attributes, and the one that is allowed is `cfg`: a string whose predicate is false is not a line of the assembly.
// The harness builds without `--release`, so `debug_assertions` is on and the truth depends on that profile: a change of profile is not a toolchain diff.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                #[cfg(debug_assertions)]
                "add {x}, 1",
                #[cfg(not(debug_assertions))]
                "add {x}, 100",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

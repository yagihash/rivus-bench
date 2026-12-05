use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An option tells the compiler what the block does not do, or how the template is written; the run is the same as without it, except `noreturn`.
// `readonly`: the block reads memory but does not write it. The address is an input, and the value is read through it.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = if d() { 5 } else { 7 };
        let y: u64;
        unsafe {
            asm!(
                "mov {o}, qword ptr [{p}]",
                p = in(reg) &v,
                o = lateout(reg) y,
                options(readonly, nostack),
            );
        }
        t(100 + y as i32);
    }
    t(9);
}

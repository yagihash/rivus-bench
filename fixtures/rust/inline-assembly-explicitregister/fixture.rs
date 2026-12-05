use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An explicit register is a string, the name of the register: the template can use it by name, and the compiler puts the value there.
pub fn fixture() {
    let _a = p("fixture.rs:7:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut a: u64 = if d() { 5 } else { 7 };
        let b: u64 = 3;
        let y: u64;
        unsafe {
            asm!(
                "add rax, rcx",
                "mov rdx, rax",
                inout("rax") a,
                in("rcx") b,
                lateout("rdx") y,
                options(nomem, nostack),
            );
        }
        t(100 + a as i32);
        t(200 + y as i32);
    }
    t(9);
}

use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// `clobber_abi("C")` says that the block changes every register that a call of the C ABI may change (rax, rcx, rdx, rsi, rdi, r8-r11, the vector registers, ...), so the compiler keeps nothing in them across the block. A list of ABIs is allowed, with a trailing comma, and the outputs of the block have to be explicit registers.
pub fn fixture() {
    let _a = p("fixture.rs:7:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "mov rcx, 1",
                "add rax, rcx",
                inout("rax") x,
                clobber_abi("C"),
            );
            asm!(
                "mov rdx, 2",
                "add rax, rdx",
                inout("rax") x,
                clobber_abi("sysv64", "win64",),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

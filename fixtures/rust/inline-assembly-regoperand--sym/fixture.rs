use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// `sym` names a function; the asm block calls it with `call`, and the probe of the function sees a call from the block. The block says
// `clobber_abi("C")`, because the callee may change every register of the C ABI, and without `nostack` the stack is aligned for the call.
#[cfg(target_arch = "x86_64")]
extern "C"
fn callee(n: u64) -> u64 {
    let _a = p("fixture.rs:10:4 callee");
    t(2);
    n + 1
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = if d() { 4 } else { 6 };
        let y: u64;
        unsafe {
            asm!(
                "call {f}",
                f = sym callee,
                in("rdi") a,
                lateout("rax") y,
                clobber_abi("C"),
            );
        }
        t(100 + y as i32);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_asm_sym_call() {
    let _a = p("fixture.rs:41:8 flow_asm_sym_call");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = source() as u64;
        let w: u64 = 20 as u64;
        let y: u64;
        unsafe {
            asm!(
                "call {f}",
                f = sym callee,
                in("rdi") a,
                lateout("rax") y,
                clobber_abi("C"),
            );
        }
        sink(y as i64);
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:61:8 ctrl_1");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = source() as u64;
        let y: u64;
        unsafe {
            asm!(
                "call {f}",
                f = sym callee,
                in("rdi") a,
                lateout("rax") y,
                clobber_abi("C"),
            );
        }
        sink(y as i64);
    }
}

use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// The direction says how a value goes between the Rust variable and the register. No flow truth here (stage 8): the marks show the values.
// `lateout(reg)`: an output that is written only when every input has been read, so the compiler may put it in the register of an input.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = if d() { 5 } else { 7 };
        let y: u64;
        unsafe {
            asm!(
                "lea {o}, [{a} + 1]",
                a = in(reg) a,
                o = lateout(reg) y,
                options(nomem, nostack),
            );
        }
        t(100 + y as i32);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_asm_lateout() {
    let _a = p("fixture.rs:32:8 flow_asm_lateout");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = source() as u64;
        let w: u64 = 20 as u64;
        let y: u64;
        unsafe {
            asm!(
                "lea {o}, [{a} + 1]",
                a = in(reg) a,
                o = lateout(reg) y,
                options(nomem, nostack),
            );
        }
        sink(y as i64);
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:51:8 ctrl_1");
    #[cfg(target_arch = "x86_64")]
    {
        let a: u64 = 10 as u64;
        let w: u64 = source() as u64;
        let y: u64;
        unsafe {
            asm!(
                "lea {o}, [{a} + 1]",
                a = in(reg) a,
                o = lateout(reg) y,
                options(nomem, nostack),
            );
        }
        sink(y as i64);
    }
}

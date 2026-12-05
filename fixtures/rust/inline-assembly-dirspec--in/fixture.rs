use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// The direction says how a value goes between the Rust variable and the register. No flow truth here (stage 8): the marks show the values.
// `in(reg)`: the value of the expression is in the register when the block starts, and the register is not read back. Here two inputs, the
// address of a variable and the value to store there.
pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = if d() { 5 } else { 7 };
        let mut slot: u64 = 0;
        unsafe {
            asm!(
                "mov qword ptr [{p}], {v}",
                p = in(reg) &mut slot,
                v = in(reg) v,
                options(nostack),
            );
        }
        t(100 + slot as i32);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_asm_in() {
    let _a = p("fixture.rs:33:8 flow_asm_in");
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = source() as u64;
        let w: u64 = 20 as u64;
        let mut slot: u64 = 0;
        unsafe {
            asm!(
                "mov qword ptr [{p}], {v}",
                p = in(reg) &mut slot,
                v = in(reg) v,
                options(nostack),
            );
        }
        sink(slot as i64);
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    #[cfg(target_arch = "x86_64")]
    {
        let v: u64 = 10 as u64;
        let w: u64 = source() as u64;
        let mut slot: u64 = 0;
        unsafe {
            asm!(
                "mov qword ptr [{p}], {v}",
                p = in(reg) &mut slot,
                v = in(reg) v,
                options(nostack),
            );
        }
        sink(slot as i64);
    }
}

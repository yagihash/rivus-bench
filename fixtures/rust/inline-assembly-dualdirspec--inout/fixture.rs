use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// A value goes in and out through one register. No flow truth here (stage 8): the marks show the values.
// `inout(reg) x`: the register has the value of `x` when the block starts, and `x` has the register's value after it.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_asm_inout() {
    let _a = p("fixture.rs:30:8 flow_asm_inout");
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = source() as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        sink(x as i64);
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:47:8 ctrl_1");
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = 10 as u64;
        let w: u64 = source() as u64;
        unsafe {
            asm!(
                "add {x}, 5",
                x = inout(reg) x,
                options(nomem, nostack),
            );
        }
        sink(x as i64);
    }
}

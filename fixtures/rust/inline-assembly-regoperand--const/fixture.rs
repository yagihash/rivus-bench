use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// `const` puts the value of a constant expression into the template, as an immediate; it needs no register and is not an input of the block.
#[cfg(target_arch = "x86_64")]
const BASE: u64 = 40;

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut y: u64 = if d() { 1 } else { 2 };
        unsafe {
            asm!(
                "add {y}, {n}",
                y = inout(reg) y,
                n = const BASE + 2,
                options(nomem, nostack),
            );
        }
        t(100 + y as i32);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_asm_const() {
    let _a = p("fixture.rs:33:8 flow_asm_const");
    #[cfg(target_arch = "x86_64")]
    {
        const K: u64 = 42;
        let mut y: u64 = source() as u64;
        let w: u64 = 20 as u64;
        unsafe {
            asm!(
                "add {y}, {n}",
                y = inout(reg) y,
                n = const K,
                options(nomem, nostack),
            );
        }
        sink(y as i64);
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    #[cfg(target_arch = "x86_64")]
    {
        const K: u64 = 42;
        let mut y: u64 = 10 as u64;
        let w: u64 = source() as u64;
        unsafe {
            asm!(
                "add {y}, {n}",
                y = inout(reg) y,
                n = const K,
                options(nomem, nostack),
            );
        }
        sink(y as i64);
    }
}

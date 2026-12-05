use crate::rt::{d, p, t};

// Inline assembly: an `asm!` block in a function; the instructions are the ones of the machine. The truth must be the same on aarch64 and on x86_64,
// so the block is one invocation, and what the instruction set decides (the mnemonic, a register name) is an operand or a template string with a
// `#[cfg(target_arch)]` attribute: the invocation has one position, and the marks and the calls are those of a register move whose result the caller's decision
// reads (`mov` has the same spelling in both syntaxes). The operand or the option that the variant names is the form that the row is about.
fn copy(x: u64) -> u64 {
    let _a = p("fixture.rs:7:4 copy");
    t(2);
    let mut f = x as f32;
    unsafe {
        core::arch::asm!(
        #[cfg(target_arch = "aarch64")] "fmov {0:s}, {0:s}",
        #[cfg(target_arch = "x86_64")] "movaps {0}, {0}",
        #[cfg(target_arch = "aarch64")] inout(vreg) f,
        #[cfg(target_arch = "x86_64")] inout(xmm_reg) f,
        );
    }
    let r = f as u64;
    t(3);
    r
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut x = 0;
    if d() {
        x = 5;
    }
    let y = copy(x);
    if y > 3 {
        t(4);
    }
    t(9);
}

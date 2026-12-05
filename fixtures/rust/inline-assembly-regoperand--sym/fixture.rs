use crate::rt::{d, p, t};

// Inline assembly: an `asm!` block in a function; the instructions are the ones of the machine. The truth must be the same on aarch64 and on x86_64,
// so the block is one invocation, and what the instruction set decides (the mnemonic, a register name) is an operand or a template string with a
// `#[cfg(target_arch)]` attribute: the invocation has one position, and the marks and the calls are those of a register move whose result the caller's decision
// reads (`mov` has the same spelling in both syntaxes). The operand or the option that the variant names is the form that the row is about.

extern "C"
fn mark() {
    let _a = p("fixture.rs:9:4 mark");
    t(5);
}

fn copy(x: u64) -> u64 {
    let _a = p("fixture.rs:14:4 copy");
    t(2);
    let r = x;
    unsafe {
        core::arch::asm!(
        #[cfg(target_arch = "aarch64")] "bl {0}",
        #[cfg(target_arch = "x86_64")] "call {0}",
        sym mark,
        clobber_abi("C"),
        );
    }
    t(3);
    r
}

pub fn fixture() {
    let _a = p("fixture.rs:30:8 fixture");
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

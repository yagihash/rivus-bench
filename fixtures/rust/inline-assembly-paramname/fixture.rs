use crate::rt::{d, p, t};
#[cfg(target_arch = "x86_64")]
use std::arch::asm;

// x86_64 only (the row has `arch`): the truth is taken in CI. On another machine the block is not there and `fixture` only marks.
// An operand can have a name (`name = ..`) that the template uses as `{name}`; a name can be a keyword (an IDENTIFIER_OR_KEYWORD). The operand
// without a name is `{0}`, `{1}`, ... by its position. No flow truth here (stage 8): the marks show the values.
pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    #[cfg(target_arch = "x86_64")]
    {
        let mut x: u64 = if d() { 5 } else { 7 };
        let y: u64 = 3;
        unsafe {
            asm!(
                "add {x}, {0}",
                "add {x}, {type}",
                in(reg) y,
                x = inout(reg) x,
                type = in(reg) y,
                options(nomem, nostack),
            );
        }
        t(100 + x as i32);
    }
    t(9);
}

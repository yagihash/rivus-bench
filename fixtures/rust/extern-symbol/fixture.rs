use crate::rt::{d, p, t};

// A call that is resolved by symbol: `greet` is defined with `#[unsafe(no_mangle)]` (edition 2024) and the same crate declares it
// again in an `unsafe extern "C"` block. The source of `unsafe { ffi::greet() }` reaches only the declaration, an item with no body;
// the linker connects it to the definition by the symbol name. The probe stands in the definition, which is the observed frame.
#[unsafe(no_mangle)]
pub extern "C"
fn greet() {
    let _a = p("fixture.rs:8:4 greet");
    t(2);
}

mod ffi {
    unsafe extern "C" {
        pub unsafe fn greet();
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:19:8 fixture");
    t(1);
    if d() {
        t(3);
    }
    unsafe { ffi::greet() };
    t(9);
}

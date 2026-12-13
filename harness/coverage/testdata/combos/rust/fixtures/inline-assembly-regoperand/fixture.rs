pub fn fixture() {
    t(1);
    unsafe {
        core::arch::asm!("nop", in("rax") 1);
    }
}

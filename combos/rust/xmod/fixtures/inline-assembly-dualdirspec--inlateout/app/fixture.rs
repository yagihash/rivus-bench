use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("app/fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{source};

pub fn flow_asm_inlateout_x_xmod() {
    let _a = p("app/fixture.rs:12:8 flow_asm_inlateout_x_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_e(ctx_s);
}

pub fn ctrl_1_xmod() {
    let _a = p("app/fixture.rs:18:8 ctrl_1_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_c(ctx_s);
}

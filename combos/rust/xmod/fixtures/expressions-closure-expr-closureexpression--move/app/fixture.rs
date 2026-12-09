use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("app/fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{source, source_string};

pub fn flow_copy_at_creation_xmod() {
    let _a = p("app/fixture.rs:12:8 flow_copy_at_creation_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_e(ctx_s);
}

pub fn ctrl_1_xmod() {
    let _a = p("app/fixture.rs:18:8 ctrl_1_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_c(ctx_s);
}

pub fn flow_copy_at_creation_string_xmod() {
    let _a = p("app/fixture.rs:24:8 flow_copy_at_creation_string_xmod");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_se(ctx_s);
}

pub fn ctrl_2_xmod() {
    let _a = p("app/fixture.rs:30:8 ctrl_2_xmod");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_sc(ctx_s);
}

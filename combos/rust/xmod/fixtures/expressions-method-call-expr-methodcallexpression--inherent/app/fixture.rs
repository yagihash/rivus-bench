use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("app/fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{source, source_string};

pub fn flow_receiver_xmod() {
    let _a = p("app/fixture.rs:12:8 flow_receiver_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_e(ctx_s);
}

pub fn ctrl_1_xmod() {
    let _a = p("app/fixture.rs:18:8 ctrl_1_xmod");
    let ctx_s = source();
    xmod_lib::ctx_xmod_c(ctx_s);
}

pub fn flow_receiver_string_xmod() {
    let _a = p("app/fixture.rs:24:8 flow_receiver_string_xmod");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_se(ctx_s);
}

pub fn ctrl_2_xmod() {
    let _a = p("app/fixture.rs:30:8 ctrl_2_xmod");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_sc(ctx_s);
}

pub fn flow_receiver_xmod_deep() {
    let _a = p("app/fixture.rs:36:8 flow_receiver_xmod_deep");
    let ctx_s = source();
    xmod_lib::ctx_xmod_deep_e(ctx_s);
}

pub fn flow_receiver_xmod_method() {
    let _a = p("app/fixture.rs:42:8 flow_receiver_xmod_method");
    let ctx_s = source();
    xmod_lib::ClientE::open(ctx_s);
}

pub fn ctrl_1_xmod_deep() {
    let _a = p("app/fixture.rs:48:8 ctrl_1_xmod_deep");
    let ctx_s = source();
    xmod_lib::ctx_xmod_deep_c(ctx_s);
}

pub fn ctrl_1_xmod_method() {
    let _a = p("app/fixture.rs:54:8 ctrl_1_xmod_method");
    let ctx_s = source();
    xmod_lib::ClientC::open(ctx_s);
}

pub fn flow_receiver_string_xmod_deep() {
    let _a = p("app/fixture.rs:60:8 flow_receiver_string_xmod_deep");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_deep_se(ctx_s);
}

pub fn flow_receiver_string_xmod_method() {
    let _a = p("app/fixture.rs:66:8 flow_receiver_string_xmod_method");
    let ctx_s = source_string();
    xmod_lib::ClientSE::open(ctx_s);
}

pub fn ctrl_2_xmod_deep() {
    let _a = p("app/fixture.rs:72:8 ctrl_2_xmod_deep");
    let ctx_s = source_string();
    xmod_lib::ctx_xmod_deep_sc(ctx_s);
}

pub fn ctrl_2_xmod_method() {
    let _a = p("app/fixture.rs:78:8 ctrl_2_xmod_method");
    let ctx_s = source_string();
    xmod_lib::ClientSC::open(ctx_s);
}

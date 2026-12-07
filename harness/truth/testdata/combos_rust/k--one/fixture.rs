use crate::rt::{d, p, source, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

pub fn flow_then_file() {
    let _a = p("fixture.rs:11:8 flow_then_file");
    let s = source();
    carrier_file::ctx_file(s);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:17:8 ctrl_1_file");
    let s = source();
    carrier_file::ctx_file_ctrl(s);
}

pub fn flow_then_pkg() {
    let _a = p("fixture.rs:23:8 flow_then_pkg");
    let s = source();
    ext::ctx_pkg(s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:29:8 ctrl_1_pkg");
    let s = source();
    ext::ctx_pkg_ctrl(s);
}

use crate::rt::{d, p, sink};

pub fn ctx_file(src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file");
    let u = 20;
    let mut x = u;
    if d() {
        x = src;
    }
    sink(x);
}

pub fn ctx_file_ctrl(src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_ctrl");
    let u = src;
    let mut x = 20;
    if d() {
        x = 10;
    }
    sink(x);
    let _k = &u;
}

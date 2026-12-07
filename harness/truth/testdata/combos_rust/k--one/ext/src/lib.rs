use rivus_bench_rt::rt::{d, p, sink};

pub fn ctx_pkg(src: i64) {
    let _a = p("ext/src/lib.rs:3:8 ctx_pkg");
    let u = 20;
    let mut x = u;
    if d() {
        x = src;
    }
    sink(x);
}

pub fn ctx_pkg_ctrl(src: i64) {
    let _a = p("ext/src/lib.rs:13:8 ctx_pkg_ctrl");
    let u = src;
    let mut x = 20;
    if d() {
        x = 10;
    }
    sink(x);
    let _k = &u;
}

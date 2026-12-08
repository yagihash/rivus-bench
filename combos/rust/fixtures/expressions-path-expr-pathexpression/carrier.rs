use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = ctx_src;
    let _k = 20;
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = 10;
    let _k = ctx_src;
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:35:8 ctx_file_se");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_sc");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:7:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:20:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:33:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:46:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

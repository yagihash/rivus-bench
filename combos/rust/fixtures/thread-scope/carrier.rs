use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("carrier.rs:8:25 closure");
        let h = s.spawn(move || {
            let _a = p("carrier.rs:10:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:20:8 ctx_file_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("carrier.rs:25:25 closure");
        let h = s.spawn(move || {
            let _a = p("carrier.rs:27:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:37:8 ctx_file_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("carrier.rs:42:25 closure");
        let h = s.spawn(move || {
            let _a = p("carrier.rs:44:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:54:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("carrier.rs:59:25 closure");
        let h = s.spawn(move || {
            let _a = p("carrier.rs:61:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

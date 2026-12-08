use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:10:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:20:8 ctx_file_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:27:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:37:8 ctx_file_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:44:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:54:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("carrier.rs:61:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:24:8 ctx_file_i");
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:45:8 ctx_file_c");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:66:8 ctx_file_se");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:87:8 ctx_file_sc");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

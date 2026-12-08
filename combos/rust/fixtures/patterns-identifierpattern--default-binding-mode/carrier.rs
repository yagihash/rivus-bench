use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:32:8 ctx_file_c");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:61:8 ctx_file_se");
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:90:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}

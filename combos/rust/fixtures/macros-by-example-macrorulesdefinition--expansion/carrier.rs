use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:22:8 ctx_file_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

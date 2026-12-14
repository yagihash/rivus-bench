use crate::rt::{p, d};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("carrier.rs:10:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("carrier.rs:14:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("carrier.rs:19:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctx_file_i(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:26:8 ctx_file_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("carrier.rs:33:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("carrier.rs:37:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("carrier.rs:42:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:49:8 ctx_file_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("carrier.rs:56:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("carrier.rs:60:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("carrier.rs:65:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

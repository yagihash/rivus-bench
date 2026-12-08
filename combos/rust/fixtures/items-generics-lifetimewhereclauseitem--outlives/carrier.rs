use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("carrier.rs:5:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("carrier.rs:21:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:35:8 ctx_file_se");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("carrier.rs:37:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_sc");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("carrier.rs:53:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

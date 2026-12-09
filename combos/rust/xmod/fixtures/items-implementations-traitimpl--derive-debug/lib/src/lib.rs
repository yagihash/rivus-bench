#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("lib/src/lib.rs:13:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("lib/src/lib.rs:33:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:46:8 ctx_xmod_se");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("lib/src/lib.rs:53:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:66:8 ctx_xmod_sc");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("lib/src/lib.rs:73:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

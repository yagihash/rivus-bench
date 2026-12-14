#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:10:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:16:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:36:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:42:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:58:8 ctx_xmod_se");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:62:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:68:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:84:8 ctx_xmod_sc");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:88:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:94:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

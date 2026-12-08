#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("ext/src/lib.rs:11:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("ext/src/lib.rs:16:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:39:8 ctx_pkg_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("ext/src/lib.rs:44:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("ext/src/lib.rs:49:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || ctx_src < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:72:8 ctx_pkg_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("ext/src/lib.rs:77:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("ext/src/lib.rs:82:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:105:8 ctx_pkg_se");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("ext/src/lib.rs:110:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("ext/src/lib.rs:115:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = ctx_src;
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:138:8 ctx_pkg_sc");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("ext/src/lib.rs:143:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("ext/src/lib.rs:148:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

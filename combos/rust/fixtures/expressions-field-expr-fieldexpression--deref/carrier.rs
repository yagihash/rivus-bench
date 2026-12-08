use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("carrier.rs:14:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:27:8 ctx_file_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("carrier.rs:38:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("carrier.rs:62:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:75:8 ctx_file_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("carrier.rs:86:12 deref");
            &self.0
        }
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}

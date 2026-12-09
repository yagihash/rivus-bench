#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:14:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:19:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("lib/src/lib.rs:26:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:31:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("lib/src/lib.rs:41:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:60:8 ctx_xmod_c");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:68:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:73:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("lib/src/lib.rs:80:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:85:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("lib/src/lib.rs:95:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:114:8 ctx_xmod_se");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:122:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:127:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("lib/src/lib.rs:134:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:139:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("lib/src/lib.rs:149:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:168:8 ctx_xmod_sc");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:176:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:181:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("lib/src/lib.rs:188:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:193:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("lib/src/lib.rs:203:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
}

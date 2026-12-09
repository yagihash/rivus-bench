#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:14:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:19:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:26:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:31:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("lib/src/lib.rs:40:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = 20;
    let _k = 30;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:58:8 ctx_xmod_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:66:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:71:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:78:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:83:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("lib/src/lib.rs:92:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: i64 = 10;
    let y: i64 = 20;
    let _k = ctx_src;
    x += &y;
    let d: i64 = 40;
    let e: i64 = 50;
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink(o);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:110:8 ctx_xmod_se");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:118:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:123:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:130:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:135:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("lib/src/lib.rs:144:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = ctx_src;
    let y: String = "c20".to_string();
    let _k = "c30".to_string();
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:162:8 ctx_xmod_sc");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:170:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("lib/src/lib.rs:175:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:182:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("lib/src/lib.rs:187:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("lib/src/lib.rs:196:12 add_assign");
            self.0.plus_assign(&o.0);
        }
    }
    let mut x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let _k = ctx_src;
    x += &y;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let mut w = OvA(d);
    let v = OvA(e);
    w += v;
    let o = x.join(w.0);
    sink_string(o);
}

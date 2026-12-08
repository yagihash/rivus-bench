use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("carrier.rs:11:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("carrier.rs:16:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("carrier.rs:23:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("carrier.rs:28:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("carrier.rs:37:12 add_assign");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:55:8 ctx_file_c");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("carrier.rs:63:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("carrier.rs:68:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("carrier.rs:75:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("carrier.rs:80:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("carrier.rs:89:12 add_assign");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:107:8 ctx_file_se");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("carrier.rs:115:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("carrier.rs:120:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("carrier.rs:127:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("carrier.rs:132:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("carrier.rs:141:12 add_assign");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:159:8 ctx_file_sc");
    trait OvJ: Sized {
        fn plus_assign(&mut self, o: &Self);
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus_assign(&mut self, o: &i64) {
            let _a = p("carrier.rs:167:12 plus_assign");
            *self += o;
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("carrier.rs:172:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus_assign(&mut self, o: &String) {
            let _a = p("carrier.rs:179:12 plus_assign");
            self.push_str(o);
        }
    
        fn join(self, o: String) -> String {
            let _a = p("carrier.rs:184:12 join");
            self + &o
        }
    }
    
    struct OvA<T>(T);
    
    impl<T: OvJ> std::ops::AddAssign for OvA<T> {
        fn add_assign(&mut self, o: OvA<T>) {
            let _a = p("carrier.rs:193:12 add_assign");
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

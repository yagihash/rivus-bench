use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:7:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:13:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("carrier.rs:21:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("carrier.rs:29:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:40:8 ctx_file_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:44:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:50:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("carrier.rs:58:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("carrier.rs:66:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:77:8 ctx_file_se");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:81:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:87:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("carrier.rs:95:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("carrier.rs:103:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:114:8 ctx_file_sc");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:118:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:124:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("carrier.rs:132:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("carrier.rs:140:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}

use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:31:8 ctx_file_se");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:45:8 ctx_file_sc");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}

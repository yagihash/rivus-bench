use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_take();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_take();
    sink(r);
}

use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("carrier.rs:8:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("carrier.rs:24:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

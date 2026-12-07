use crate::rt::{p, d, sink};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:7:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:27:8 ctx_file_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:31:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

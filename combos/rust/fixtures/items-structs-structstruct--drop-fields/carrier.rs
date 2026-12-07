use crate::rt::{p, sink};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:7:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:27:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

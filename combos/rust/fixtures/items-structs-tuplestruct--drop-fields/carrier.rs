use crate::rt::{p, sink, sink_string};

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
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:20:8 ctx_file_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:24:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:37:8 ctx_file_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:41:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:54:8 ctx_file_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:58:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

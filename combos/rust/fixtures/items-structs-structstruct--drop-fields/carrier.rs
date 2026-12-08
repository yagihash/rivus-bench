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

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:43:8 ctx_file_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:47:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:63:8 ctx_file_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:67:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

use crate::rt::{p, sink, sink_string};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    fn fl_diverge() -> ! {
        let _a = p("carrier.rs:5:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:11:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:22:8 ctx_file_c");
    fn fl_diverge() -> ! {
        let _a = p("carrier.rs:24:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:30:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:41:8 ctx_file_si");
    fn fl_diverge() -> ! {
        let _a = p("carrier.rs:43:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:49:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:60:8 ctx_file_sc");
    fn fl_diverge() -> ! {
        let _a = p("carrier.rs:62:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("carrier.rs:68:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

use crate::rt::{p, sink, sink_string};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("carrier.rs:9:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:25:8 ctx_file_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("carrier.rs:31:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: i64 = c.a.v;
    sink(r);
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:47:8 ctx_file_si");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("carrier.rs:53:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:69:8 ctx_file_sc");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("carrier.rs:75:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

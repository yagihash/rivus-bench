use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("carrier.rs:9:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:21:8 ctx_file_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("carrier.rs:27:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_se");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("carrier.rs:45:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:57:8 ctx_file_sc");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("carrier.rs:63:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

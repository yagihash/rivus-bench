use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("carrier.rs:9:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("carrier.rs:29:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

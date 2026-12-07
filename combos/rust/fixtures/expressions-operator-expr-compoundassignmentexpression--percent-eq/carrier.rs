use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("carrier.rs:8:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:25:8 ctx_file_c");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("carrier.rs:30:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

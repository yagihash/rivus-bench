use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("carrier.rs:9:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("carrier.rs:16:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:32:8 ctx_file_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("carrier.rs:38:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("carrier.rs:45:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:61:8 ctx_file_se");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("carrier.rs:67:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("carrier.rs:74:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:90:8 ctx_file_sc");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("carrier.rs:96:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("carrier.rs:103:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = "c30".to_string();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

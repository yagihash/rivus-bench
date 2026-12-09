use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:18:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:25:12 index_mut");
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
    r
}

pub fn flow_written_thread() {
    let _a = p("fixture.rs:41:8 flow_written_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:44:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:53:8 ctx_mpsc_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:59:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:66:12 index_mut");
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
    r
}

pub fn flow_written_mpsc() {
    let _a = p("fixture.rs:82:8 flow_written_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:88:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:101:8 ctx_scope_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:107:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:114:12 index_mut");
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
    r
}

pub fn flow_written_scope() {
    let _a = p("fixture.rs:130:8 flow_written_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:133:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:135:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:145:8 ctx_thread_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:151:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:158:12 index_mut");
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
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:174:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:177:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:186:8 ctx_mpsc_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:192:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:199:12 index_mut");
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
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:215:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:221:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:234:8 ctx_scope_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:240:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:247:12 index_mut");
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
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:263:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:266:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:268:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

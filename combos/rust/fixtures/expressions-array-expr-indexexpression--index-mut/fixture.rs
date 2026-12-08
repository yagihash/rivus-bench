use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:21:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:28:12 index_mut");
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

pub fn flow_written_call() {
    let _a = p("fixture.rs:44:8 flow_written_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_written_generic() {
    let _a = p("fixture.rs:50:8 flow_written_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:63:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:70:12 index_mut");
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

pub fn flow_written_file() {
    let _a = p("fixture.rs:86:8 flow_written_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_written_pkg() {
    let _a = p("fixture.rs:92:8 flow_written_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_written_closure() {
    let _a = p("fixture.rs:98:8 flow_written_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:107:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:114:16 index_mut");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:139:8 CtxImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:145:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:152:16 index_mut");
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
}

pub fn flow_written_iface() {
    let _a = p("fixture.rs:169:8 flow_written_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_written_field() {
    let _a = p("fixture.rs:180:8 flow_written_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:190:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:197:12 index_mut");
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

pub fn flow_written_elem() {
    let _a = p("fixture.rs:213:8 flow_written_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:222:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:229:12 index_mut");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:245:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_written_ref() {
    let _a = p("fixture.rs:250:8 flow_written_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:260:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:267:12 index_mut");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:283:8 ctx_call_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:289:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:296:12 index_mut");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:312:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:318:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:331:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:338:12 index_mut");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:354:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:360:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:366:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:369:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:375:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:382:16 index_mut");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:413:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:420:16 index_mut");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:437:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:458:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:465:12 index_mut");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:490:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:497:12 index_mut");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:528:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:535:12 index_mut");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:551:8 ctx_call_se");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:557:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:564:12 index_mut");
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

pub fn flow_written_string_call() {
    let _a = p("fixture.rs:580:8 flow_written_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_written_string_generic() {
    let _a = p("fixture.rs:586:8 flow_written_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:592:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:599:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:606:12 index_mut");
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

pub fn flow_written_string_file() {
    let _a = p("fixture.rs:622:8 flow_written_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_written_string_pkg() {
    let _a = p("fixture.rs:628:8 flow_written_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_written_string_closure() {
    let _a = p("fixture.rs:634:8 flow_written_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:637:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:643:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:650:16 index_mut");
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
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:675:8 CtxImplSE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:681:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:688:16 index_mut");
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
}

pub fn flow_written_string_iface() {
    let _a = p("fixture.rs:705:8 flow_written_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_written_string_field() {
    let _a = p("fixture.rs:716:8 flow_written_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:726:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:733:12 index_mut");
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

pub fn flow_written_string_elem() {
    let _a = p("fixture.rs:749:8 flow_written_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:758:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:765:12 index_mut");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:781:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_written_string_ref() {
    let _a = p("fixture.rs:786:8 flow_written_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:796:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:803:12 index_mut");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:819:8 ctx_call_sc");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:825:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:832:12 index_mut");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:848:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:854:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:860:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:867:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:874:12 index_mut");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:890:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:896:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:902:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:905:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:911:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:918:16 index_mut");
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
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:943:8 CtxImplSC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:949:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:956:16 index_mut");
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
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:973:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:984:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:994:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:1001:12 index_mut");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1017:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:1026:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:1033:12 index_mut");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1049:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1054:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:1064:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:1071:12 index_mut");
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

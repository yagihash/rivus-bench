use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:14:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:20:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn flow_first_try_rethrow() {
    let _a = p("fixture.rs:44:8 flow_first_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:47:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:54:8 ctx_tryq_etryrethrowq");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:60:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_first_try_rethrow_q() {
    let _a = p("fixture.rs:79:8 flow_first_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:86:8 ctx_try_etryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:88:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:94:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_first_try_swallow() {
    let _a = p("fixture.rs:119:8 flow_first_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:125:8 ctx_try_etryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:127:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:133:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_first_try_return() {
    let _a = p("fixture.rs:154:8 flow_first_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:162:8 ctx_try_ctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:164:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:170:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn ctrl_1_try_rethrow() {
    let _a = p("fixture.rs:194:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:197:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:204:8 ctx_tryq_ctryrethrowq");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:210:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:229:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:236:8 ctx_try_ctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:238:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:244:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:269:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:275:8 ctx_try_ctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:277:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:283:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:304:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:312:8 ctx_try_setryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:314:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:320:16 index");
                &self.0[i]
            }
        }
        let _k = "c30".to_string();
        let p = ctx_src;
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn flow_first_string_try_rethrow() {
    let _a = p("fixture.rs:344:8 flow_first_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:347:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:354:8 ctx_tryq_setryrethrowq");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:360:12 index");
            &self.0[i]
        }
    }
    let _k = "c30".to_string();
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_first_string_try_rethrow_q() {
    let _a = p("fixture.rs:379:8 flow_first_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:386:8 ctx_try_setryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:388:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:394:16 index");
                &self.0[i]
            }
        }
        let _k = "c30".to_string();
        let p = ctx_src;
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_first_string_try_swallow() {
    let _a = p("fixture.rs:419:8 flow_first_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:425:8 ctx_try_setryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:427:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:433:16 index");
                &self.0[i]
            }
        }
        let _k = "c30".to_string();
        let p = ctx_src;
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_first_string_try_return() {
    let _a = p("fixture.rs:454:8 flow_first_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:462:8 ctx_try_sctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:464:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:470:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = "c10".to_string();
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn ctrl_2_try_rethrow() {
    let _a = p("fixture.rs:494:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:497:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:504:8 ctx_tryq_sctryrethrowq");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:510:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:529:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:536:8 ctx_try_sctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:538:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:544:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = "c10".to_string();
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:569:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:575:8 ctx_try_sctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:577:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:583:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = "c10".to_string();
        let q = "c20".to_string();
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:604:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:14:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:20:16 deref");
                &self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn flow_read_try_rethrow() {
    let _a = p("fixture.rs:40:8 flow_read_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:43:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:50:8 ctx_tryq_etryrethrowq");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:56:12 deref");
            &self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_read_try_rethrow_q() {
    let _a = p("fixture.rs:71:8 flow_read_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:78:8 ctx_try_etryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:80:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:86:16 deref");
                &self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_read_try_swallow() {
    let _a = p("fixture.rs:104:8 flow_read_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:110:8 ctx_try_etryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:112:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:118:16 deref");
                &self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_read_try_return() {
    let _a = p("fixture.rs:133:8 flow_read_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:141:8 ctx_try_ctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:143:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:149:16 deref");
                &self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn ctrl_1_try_rethrow() {
    let _a = p("fixture.rs:169:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:172:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:179:8 ctx_tryq_ctryrethrowq");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:185:12 deref");
            &self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:200:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:207:8 ctx_try_ctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:209:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:215:16 deref");
                &self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:233:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:239:8 ctx_try_ctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:241:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:247:16 deref");
                &self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink(v);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:262:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:270:8 ctx_try_setryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:272:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:278:16 deref");
                &self.0
            }
        }
        let a: String = ctx_src;
        let _k = "c20".to_string();
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn flow_read_string_try_rethrow() {
    let _a = p("fixture.rs:298:8 flow_read_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:301:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:308:8 ctx_tryq_setryrethrowq");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:314:12 deref");
            &self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c20".to_string();
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_read_string_try_rethrow_q() {
    let _a = p("fixture.rs:329:8 flow_read_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:336:8 ctx_try_setryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:338:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:344:16 deref");
                &self.0
            }
        }
        let a: String = ctx_src;
        let _k = "c20".to_string();
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_read_string_try_swallow() {
    let _a = p("fixture.rs:362:8 flow_read_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:368:8 ctx_try_setryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:370:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:376:16 deref");
                &self.0
            }
        }
        let a: String = ctx_src;
        let _k = "c20".to_string();
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_read_string_try_return() {
    let _a = p("fixture.rs:391:8 flow_read_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:399:8 ctx_try_sctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:401:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:407:16 deref");
                &self.0
            }
        }
        let a: String = "c10".to_string();
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn ctrl_2_try_rethrow() {
    let _a = p("fixture.rs:427:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:430:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:437:8 ctx_tryq_sctryrethrowq");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:443:12 deref");
            &self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:458:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:465:8 ctx_try_sctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:467:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:473:16 deref");
                &self.0
            }
        }
        let a: String = "c10".to_string();
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:491:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:497:8 ctx_try_sctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:499:71 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:505:16 deref");
                &self.0
            }
        }
        let a: String = "c10".to_string();
        let _k = ctx_src;
        let w = OvR(a);
        let v = (*w).clone();
        sink_string(v);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:520:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

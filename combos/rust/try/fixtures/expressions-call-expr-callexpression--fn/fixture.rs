use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:14:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:16:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = ov_first(a, b);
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

pub fn flow_arg_try_rethrow() {
    let _a = p("fixture.rs:34:8 flow_arg_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:37:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:44:8 ctx_tryq_etryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:46:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = ov_first(a, b);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_try_rethrow_q() {
    let _a = p("fixture.rs:59:8 flow_arg_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:66:8 ctx_try_etryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:68:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:70:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = ov_first(a, b);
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

pub fn flow_arg_try_swallow() {
    let _a = p("fixture.rs:89:8 flow_arg_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:95:8 ctx_try_etryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:97:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:99:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = ov_first(a, b);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_try_return() {
    let _a = p("fixture.rs:114:8 flow_arg_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:122:8 ctx_try_ctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:124:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:126:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let r = ov_first(a, b);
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
    let _a = p("fixture.rs:144:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:147:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:154:8 ctx_tryq_ctryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:156:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:169:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:176:8 ctx_try_ctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:178:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:180:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let r = ov_first(a, b);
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
    let _a = p("fixture.rs:199:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:205:8 ctx_try_ctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:209:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let r = ov_first(a, b);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:224:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:232:8 ctx_try_setryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:234:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:236:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = ov_first(a, b);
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

pub fn flow_arg_string_try_rethrow() {
    let _a = p("fixture.rs:254:8 flow_arg_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:257:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:264:8 ctx_tryq_setryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:266:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_string_try_rethrow_q() {
    let _a = p("fixture.rs:279:8 flow_arg_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:286:8 ctx_try_setryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:288:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:290:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = ov_first(a, b);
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

pub fn flow_arg_string_try_swallow() {
    let _a = p("fixture.rs:309:8 flow_arg_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:315:8 ctx_try_setryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:317:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:319:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = ov_first(a, b);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_string_try_return() {
    let _a = p("fixture.rs:334:8 flow_arg_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:342:8 ctx_try_sctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:344:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:346:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let r = ov_first(a, b);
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
    let _a = p("fixture.rs:364:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:367:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:374:8 ctx_tryq_sctryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:376:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:389:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:396:8 ctx_try_sctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:398:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:400:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let r = ov_first(a, b);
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
    let _a = p("fixture.rs:419:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:425:8 ctx_try_sctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:427:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:429:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let r = ov_first(a, b);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:444:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

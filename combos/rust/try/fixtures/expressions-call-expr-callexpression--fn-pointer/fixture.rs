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
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:35:8 flow_arg_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:38:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:45:8 ctx_tryq_etryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:47:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_try_rethrow_q() {
    let _a = p("fixture.rs:61:8 flow_arg_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:68:8 ctx_try_etryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:70:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:72:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:92:8 flow_arg_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:98:8 ctx_try_etryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:100:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:102:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_try_return() {
    let _a = p("fixture.rs:118:8 flow_arg_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:126:8 ctx_try_ctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:128:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:130:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:149:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:152:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:159:8 ctx_tryq_ctryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:161:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:175:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:182:8 ctx_try_ctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:184:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:186:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:206:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:212:8 ctx_try_ctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:214:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:216:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:232:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:240:8 ctx_try_setryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:242:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:244:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:263:8 flow_arg_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:266:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:273:8 ctx_tryq_setryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:275:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let f: fn(String, String) -> String = ov_first;
    let r = f(a, b);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_string_try_rethrow_q() {
    let _a = p("fixture.rs:289:8 flow_arg_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:296:8 ctx_try_setryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:298:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:300:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:320:8 flow_arg_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:326:8 ctx_try_setryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:328:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:330:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_string_try_return() {
    let _a = p("fixture.rs:346:8 flow_arg_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:354:8 ctx_try_sctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:356:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:358:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:377:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:380:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:387:8 ctx_tryq_sctryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:389:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let f: fn(String, String) -> String = ov_first;
    let r = f(a, b);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:403:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:410:8 ctx_try_sctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:412:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:414:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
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
    let _a = p("fixture.rs:434:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:440:8 ctx_try_sctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:442:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:444:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:460:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

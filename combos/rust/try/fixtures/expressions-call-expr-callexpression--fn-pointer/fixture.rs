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
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:16:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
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
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:70:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:72:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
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
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:97:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:99:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_try_return() {
    let _a = p("fixture.rs:113:8 flow_arg_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_try_ctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:123:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:125:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:170:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:177:8 ctx_try_ctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:179:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:181:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:198:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:204:8 ctx_try_ctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:206:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:208:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:222:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:230:8 ctx_try_setryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:232:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:234:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn flow_arg_string_try_rethrow() {
    let _a = p("fixture.rs:253:8 flow_arg_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:256:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:263:8 ctx_tryq_setryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:265:8 ov_first");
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
    let _a = p("fixture.rs:279:8 flow_arg_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:286:8 ctx_try_setryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:288:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:290:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_arg_string_try_swallow() {
    let _a = p("fixture.rs:307:8 flow_arg_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:313:8 ctx_try_setryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:315:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:317:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_string_try_return() {
    let _a = p("fixture.rs:331:8 flow_arg_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:339:8 ctx_try_sctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:341:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:343:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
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
    let _a = p("fixture.rs:362:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:365:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:372:8 ctx_tryq_sctryrethrowq");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:374:8 ov_first");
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
    let _a = p("fixture.rs:388:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:395:8 ctx_try_sctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:397:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:399:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:416:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:422:8 ctx_try_sctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:424:71 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:426:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let f: fn(String, String) -> String = ov_first;
        let r = f(a, b);
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:440:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

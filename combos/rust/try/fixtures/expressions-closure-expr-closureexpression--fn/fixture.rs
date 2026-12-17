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
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:18:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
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
    let _a = p("fixture.rs:36:8 flow_arg_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:39:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:46:8 ctx_tryq_etryrethrowq");
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:50:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_try_rethrow_q() {
    let _a = p("fixture.rs:63:8 flow_arg_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:70:8 ctx_try_etryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:72:18 closure");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:76:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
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
    let _a = p("fixture.rs:95:8 flow_arg_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:101:8 ctx_try_etryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:103:18 closure");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:107:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_try_return() {
    let _a = p("fixture.rs:122:8 flow_arg_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:130:8 ctx_try_ctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:132:18 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:136:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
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
    let _a = p("fixture.rs:154:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:157:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:164:8 ctx_tryq_ctryrethrowq");
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:168:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:181:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:188:8 ctx_try_ctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:190:18 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:194:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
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
    let _a = p("fixture.rs:213:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:219:8 ctx_try_ctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:221:18 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:225:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:240:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:248:8 ctx_try_setryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:250:18 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:254:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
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
    let _a = p("fixture.rs:272:8 flow_arg_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:275:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:282:8 ctx_tryq_setryrethrowq");
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:286:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_arg_string_try_rethrow_q() {
    let _a = p("fixture.rs:299:8 flow_arg_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:306:8 ctx_try_setryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:308:18 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:312:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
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
    let _a = p("fixture.rs:331:8 flow_arg_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:337:8 ctx_try_setryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:339:18 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:343:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_string_try_return() {
    let _a = p("fixture.rs:358:8 flow_arg_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:366:8 ctx_try_sctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:368:18 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:372:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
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
    let _a = p("fixture.rs:390:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:393:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:400:8 ctx_tryq_sctryrethrowq");
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:404:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:417:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:424:8 ctx_try_sctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:426:18 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:430:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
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
    let _a = p("fixture.rs:449:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:455:8 ctx_try_sctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:457:18 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:461:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:476:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

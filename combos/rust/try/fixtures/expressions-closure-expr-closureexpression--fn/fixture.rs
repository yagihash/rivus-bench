use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:14:71 closure");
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
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:72:71 closure");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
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
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:100:71 closure");
        let base: i64 = 20;
        let u: i64 = 30;
        let f = |x: i64| {
            let _a = p("fixture.rs:104:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = ctx_src;
        let r = f(a);
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_try_return() {
    let _a = p("fixture.rs:117:8 flow_arg_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:125:8 ctx_try_ctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:127:71 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:131:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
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
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("fixture.rs:163:13 closure");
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
    let _a = p("fixture.rs:176:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:183:8 ctx_try_ctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:185:71 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:189:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:205:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:211:8 ctx_try_ctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:213:71 closure");
        let base: i64 = 20;
        let u: i64 = ctx_src;
        let f = |x: i64| {
            let _a = p("fixture.rs:217:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: i64 = 10;
        let r = f(a);
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:230:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:238:8 ctx_try_setryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:240:71 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:244:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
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
    let _a = p("fixture.rs:262:8 flow_arg_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:265:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:272:8 ctx_tryq_setryrethrowq");
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:276:13 closure");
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
    let _a = p("fixture.rs:289:8 flow_arg_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:296:8 ctx_try_setryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:298:71 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:302:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_arg_string_try_swallow() {
    let _a = p("fixture.rs:318:8 flow_arg_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:324:8 ctx_try_setryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:326:71 closure");
        let base: String = "c20".to_string();
        let u: String = "c30".to_string();
        let f = |x: String| {
            let _a = p("fixture.rs:330:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = ctx_src;
        let r = f(a);
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_arg_string_try_return() {
    let _a = p("fixture.rs:343:8 flow_arg_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:351:8 ctx_try_sctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:353:71 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:357:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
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
    let _a = p("fixture.rs:375:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:378:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:385:8 ctx_tryq_sctryrethrowq");
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("fixture.rs:389:13 closure");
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
    let _a = p("fixture.rs:402:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:409:8 ctx_try_sctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:411:71 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:415:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:431:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:437:8 ctx_try_sctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:439:71 closure");
        let base: String = "c20".to_string();
        let u: String = ctx_src;
        let f = |x: String| {
            let _a = p("fixture.rs:443:17 closure");
            let c = base.clone();
            if crate::rt::d() { x } else { c }
        };
        let a: String = "c10".to_string();
        let r = f(a);
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:456:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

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
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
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

pub fn flow_read_try_rethrow() {
    let _a = p("fixture.rs:38:8 flow_read_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:41:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:48:8 ctx_tryq_etryrethrowq");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_read_try_rethrow_q() {
    let _a = p("fixture.rs:67:8 flow_read_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:74:8 ctx_try_etryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:76:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_read_try_swallow() {
    let _a = p("fixture.rs:98:8 flow_read_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:104:8 ctx_try_etryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:106:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_read_try_return() {
    let _a = p("fixture.rs:125:8 flow_read_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:133:8 ctx_try_ctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:135:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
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
    let _a = p("fixture.rs:159:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:162:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:169:8 ctx_tryq_ctryrethrowq");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:188:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:195:8 ctx_try_ctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:197:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:219:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:225:8 ctx_try_ctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:227:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:246:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:254:8 ctx_try_setryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:256:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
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

pub fn flow_read_string_try_rethrow() {
    let _a = p("fixture.rs:280:8 flow_read_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:283:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:290:8 ctx_tryq_setryrethrowq");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_read_string_try_rethrow_q() {
    let _a = p("fixture.rs:309:8 flow_read_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:316:8 ctx_try_setryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:318:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_read_string_try_swallow() {
    let _a = p("fixture.rs:340:8 flow_read_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:346:8 ctx_try_setryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:348:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_read_string_try_return() {
    let _a = p("fixture.rs:367:8 flow_read_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:375:8 ctx_try_sctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:377:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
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
    let _a = p("fixture.rs:401:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:404:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:411:8 ctx_tryq_sctryrethrowq");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:430:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:437:8 ctx_try_sctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:439:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:461:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:467:8 ctx_try_sctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:469:71 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
        return 1;
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:488:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

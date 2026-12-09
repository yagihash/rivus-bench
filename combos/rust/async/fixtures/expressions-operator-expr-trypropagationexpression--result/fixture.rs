use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:17:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:22:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_ok_thread() {
    let _a = p("fixture.rs:45:8 flow_try_ok_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:48:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:56:8 ctx_mpsc_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:61:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:66:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_ok_mpsc() {
    let _a = p("fixture.rs:89:8 flow_try_ok_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:95:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:107:8 ctx_scope_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:112:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:117:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_ok_scope() {
    let _a = p("fixture.rs:140:8 flow_try_ok_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:143:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:145:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:154:8 ctx_thread_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:159:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:164:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || ctx_src < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_early_return_thread() {
    let _a = p("fixture.rs:187:8 flow_try_early_return_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:190:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:198:8 ctx_mpsc_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:203:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:208:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || ctx_src < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_early_return_mpsc() {
    let _a = p("fixture.rs:231:8 flow_try_early_return_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:237:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_i(ctx_v);
}

pub fn ctx_scope_i(ctx_src: i64) {
    let _a = p("fixture.rs:249:8 ctx_scope_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:254:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:259:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || ctx_src < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 40;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn flow_try_early_return_scope() {
    let _a = p("fixture.rs:282:8 flow_try_early_return_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:285:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:287:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:296:8 ctx_thread_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:301:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:306:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:329:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:332:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:340:8 ctx_mpsc_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:345:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:350:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:373:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:379:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:391:8 ctx_scope_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:396:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:401:8 conv");
        let v = r?;
        *w = -5;
        Ok(v)
    }
    let b: i64 = 20;
    let a: i64 = 10;
    let r: Result<i64, i64> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink(out);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:424:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:427:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:429:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:438:8 ctx_thread_se");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:443:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:448:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = ctx_src;
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn flow_try_ok_string_thread() {
    let _a = p("fixture.rs:471:8 flow_try_ok_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:474:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:482:8 ctx_mpsc_se");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:487:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:492:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = ctx_src;
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn flow_try_ok_string_mpsc() {
    let _a = p("fixture.rs:515:8 flow_try_ok_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:521:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:533:8 ctx_scope_se");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:538:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:543:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = ctx_src;
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = "c40".to_string();
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn flow_try_ok_string_scope() {
    let _a = p("fixture.rs:566:8 flow_try_ok_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:569:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:571:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:580:8 ctx_thread_sc");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:585:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:590:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:613:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:616:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:624:8 ctx_mpsc_sc");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:629:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:634:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:657:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:663:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:675:8 ctx_scope_sc");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:680:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:685:8 conv");
        let v = r?;
        *w = "mark".to_string();
        Ok(v)
    }
    let b: String = "c20".to_string();
    let a: String = "c10".to_string();
    let r: Result<String, String> = if d() || 30 < 0 {
        Err(b)
    } else {
        Ok(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let o = conv(r, &mut w);
    let out = match o {
        Ok(v) => if crate::rt::d() { v } else { w },
        Err(e) => e.0,
    };
    sink_string(out);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:708:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:711:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:713:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

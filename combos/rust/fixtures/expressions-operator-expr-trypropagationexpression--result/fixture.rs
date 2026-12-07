use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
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

pub fn flow_try_ok_call() {
    let _a = p("fixture.rs:45:8 flow_try_ok_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_try_ok_generic() {
    let _a = p("fixture.rs:51:8 flow_try_ok_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:57:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:63:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:68:8 conv");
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

pub fn flow_try_ok_closure() {
    let _a = p("fixture.rs:91:8 flow_try_ok_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:94:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:99:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:104:12 conv");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:136:8 CtxImplE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:141:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:146:12 conv");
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
}

pub fn flow_try_ok_iface() {
    let _a = p("fixture.rs:170:8 flow_try_ok_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_try_ok_field() {
    let _a = p("fixture.rs:181:8 flow_try_ok_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:190:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:195:8 conv");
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

pub fn flow_try_ok_elem() {
    let _a = p("fixture.rs:218:8 flow_try_ok_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:226:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:231:8 conv");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:254:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_try_ok_ref() {
    let _a = p("fixture.rs:259:8 flow_try_ok_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:268:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:273:8 conv");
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

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:296:8 ctx_call_i");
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

pub fn flow_try_early_return_call() {
    let _a = p("fixture.rs:329:8 flow_try_early_return_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_try_early_return_generic() {
    let _a = p("fixture.rs:335:8 flow_try_early_return_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:341:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:347:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:352:8 conv");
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

pub fn flow_try_early_return_closure() {
    let _a = p("fixture.rs:375:8 flow_try_early_return_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:378:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:383:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:388:12 conv");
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
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:420:8 CtxImplI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:425:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:430:12 conv");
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
}

pub fn flow_try_early_return_iface() {
    let _a = p("fixture.rs:454:8 flow_try_early_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_try_early_return_field() {
    let _a = p("fixture.rs:465:8 flow_try_early_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:474:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:479:8 conv");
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

pub fn flow_try_early_return_elem() {
    let _a = p("fixture.rs:502:8 flow_try_early_return_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:510:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:515:8 conv");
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

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:538:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_try_early_return_ref() {
    let _a = p("fixture.rs:543:8 flow_try_early_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:552:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:557:8 conv");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:580:8 ctx_call_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:585:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:590:8 conv");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:613:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:619:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:625:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:631:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:636:8 conv");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:659:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:662:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:667:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:672:12 conv");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:704:8 CtxImplC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:709:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:714:12 conv");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:738:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:749:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:758:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:763:8 conv");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:786:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:794:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:799:8 conv");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:822:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:827:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:836:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:841:8 conv");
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

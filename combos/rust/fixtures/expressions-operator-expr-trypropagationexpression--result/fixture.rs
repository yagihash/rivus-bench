use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:20:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:25:8 conv");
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
    let _a = p("fixture.rs:48:8 flow_try_ok_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_try_ok_generic() {
    let _a = p("fixture.rs:54:8 flow_try_ok_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:60:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:66:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:71:8 conv");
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

pub fn flow_try_ok_file() {
    let _a = p("fixture.rs:94:8 flow_try_ok_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_try_ok_pkg() {
    let _a = p("fixture.rs:100:8 flow_try_ok_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_try_ok_closure() {
    let _a = p("fixture.rs:106:8 flow_try_ok_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:109:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:114:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:119:12 conv");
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
        let _a = p("fixture.rs:151:8 CtxImplE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:156:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:161:12 conv");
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
    let _a = p("fixture.rs:185:8 flow_try_ok_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_try_ok_field() {
    let _a = p("fixture.rs:196:8 flow_try_ok_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:205:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:210:8 conv");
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
    let _a = p("fixture.rs:233:8 flow_try_ok_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:241:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:246:8 conv");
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
    let _a = p("fixture.rs:269:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_try_ok_ref() {
    let _a = p("fixture.rs:274:8 flow_try_ok_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:283:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:288:8 conv");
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
    let _a = p("fixture.rs:311:8 ctx_call_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:316:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:321:8 conv");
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
    let _a = p("fixture.rs:344:8 flow_try_early_return_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_try_early_return_generic() {
    let _a = p("fixture.rs:350:8 flow_try_early_return_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:356:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:362:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:367:8 conv");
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

pub fn flow_try_early_return_file() {
    let _a = p("fixture.rs:390:8 flow_try_early_return_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_try_early_return_pkg() {
    let _a = p("fixture.rs:396:8 flow_try_early_return_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_try_early_return_closure() {
    let _a = p("fixture.rs:402:8 flow_try_early_return_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:405:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:410:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:415:12 conv");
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
        let _a = p("fixture.rs:447:8 CtxImplI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:452:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:457:12 conv");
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
    let _a = p("fixture.rs:481:8 flow_try_early_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_try_early_return_field() {
    let _a = p("fixture.rs:492:8 flow_try_early_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:501:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:506:8 conv");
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
    let _a = p("fixture.rs:529:8 flow_try_early_return_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:537:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:542:8 conv");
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
    let _a = p("fixture.rs:565:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_try_early_return_ref() {
    let _a = p("fixture.rs:570:8 flow_try_early_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:579:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:584:8 conv");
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
    let _a = p("fixture.rs:607:8 ctx_call_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:612:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:617:8 conv");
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
    let _a = p("fixture.rs:640:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:646:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:652:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:658:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:663:8 conv");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:686:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:692:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:698:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:701:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:706:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:711:12 conv");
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
        let _a = p("fixture.rs:743:8 CtxImplC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:748:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:753:12 conv");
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
    let _a = p("fixture.rs:777:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:788:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:797:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:802:8 conv");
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
    let _a = p("fixture.rs:825:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:833:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:838:8 conv");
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
    let _a = p("fixture.rs:861:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:866:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:875:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:880:8 conv");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:903:8 ctx_call_se");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:908:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:913:8 conv");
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

pub fn flow_try_ok_string_call() {
    let _a = p("fixture.rs:936:8 flow_try_ok_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_try_ok_string_generic() {
    let _a = p("fixture.rs:942:8 flow_try_ok_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:948:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:954:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:959:8 conv");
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

pub fn flow_try_ok_string_file() {
    let _a = p("fixture.rs:982:8 flow_try_ok_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_try_ok_string_pkg() {
    let _a = p("fixture.rs:988:8 flow_try_ok_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_try_ok_string_closure() {
    let _a = p("fixture.rs:994:8 flow_try_ok_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:997:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:1002:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:1007:12 conv");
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
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1039:8 CtxImplSE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:1044:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:1049:12 conv");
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
}

pub fn flow_try_ok_string_iface() {
    let _a = p("fixture.rs:1073:8 flow_try_ok_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_try_ok_string_field() {
    let _a = p("fixture.rs:1084:8 flow_try_ok_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1093:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1098:8 conv");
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

pub fn flow_try_ok_string_elem() {
    let _a = p("fixture.rs:1121:8 flow_try_ok_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1129:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1134:8 conv");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1157:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_try_ok_string_ref() {
    let _a = p("fixture.rs:1162:8 flow_try_ok_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1171:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1176:8 conv");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1199:8 ctx_call_sc");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1204:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1209:8 conv");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1232:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1238:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1244:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1250:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1255:8 conv");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1278:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1284:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1290:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1293:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:1298:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:1303:12 conv");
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
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1335:8 CtxImplSC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:1340:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:1345:12 conv");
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
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1369:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1380:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1389:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1394:8 conv");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1417:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1425:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1430:8 conv");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1453:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1458:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:1467:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
        let _a = p("fixture.rs:1472:8 conv");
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

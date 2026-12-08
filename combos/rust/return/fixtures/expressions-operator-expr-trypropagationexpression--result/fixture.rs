use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    out
}

pub fn flow_try_ok_call() {
    let _a = p("fixture.rs:45:8 flow_try_ok_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_ok_generic() {
    let _a = p("fixture.rs:52:8 flow_try_ok_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:59:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:65:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:70:8 conv");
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
    out
}

pub fn flow_try_ok_closure() {
    let _a = p("fixture.rs:93:8 flow_try_ok_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:96:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:101:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:106:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:139:8 CtxImplE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:144:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:149:12 conv");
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
        out
    }
}

pub fn flow_try_ok_iface() {
    let _a = p("fixture.rs:173:8 flow_try_ok_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:186:8 CtxBoxE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:191:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:196:12 conv");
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
        self.f = out;
    }
}

pub fn flow_try_ok_field() {
    let _a = p("fixture.rs:220:8 flow_try_ok_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:229:8 ctx_elem_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:234:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:239:8 conv");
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
    [out]
}

pub fn flow_try_ok_elem() {
    let _a = p("fixture.rs:262:8 flow_try_ok_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:270:8 ctx_out_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:275:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:280:8 conv");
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
    *ctx_o = out;
}

pub fn flow_try_ok_ref() {
    let _a = p("fixture.rs:303:8 flow_try_ok_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:312:8 ctx_call_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:317:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:322:8 conv");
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
    out
}

pub fn flow_try_early_return_call() {
    let _a = p("fixture.rs:345:8 flow_try_early_return_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_early_return_generic() {
    let _a = p("fixture.rs:352:8 flow_try_early_return_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:359:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:365:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:370:8 conv");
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
    out
}

pub fn flow_try_early_return_closure() {
    let _a = p("fixture.rs:393:8 flow_try_early_return_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:396:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:401:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:406:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:439:8 CtxImplI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:444:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:449:12 conv");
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
        out
    }
}

pub fn flow_try_early_return_iface() {
    let _a = p("fixture.rs:473:8 flow_try_early_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:486:8 CtxBoxI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:491:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:496:12 conv");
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
        self.f = out;
    }
}

pub fn flow_try_early_return_field() {
    let _a = p("fixture.rs:520:8 flow_try_early_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:529:8 ctx_elem_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:534:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:539:8 conv");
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
    [out]
}

pub fn flow_try_early_return_elem() {
    let _a = p("fixture.rs:562:8 flow_try_early_return_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:570:8 ctx_out_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:575:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:580:8 conv");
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
    *ctx_o = out;
}

pub fn flow_try_early_return_ref() {
    let _a = p("fixture.rs:603:8 flow_try_early_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:612:8 ctx_call_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:617:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:622:8 conv");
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
    out
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:645:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:652:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:659:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:665:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:670:8 conv");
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
    out
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:693:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:696:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:701:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:706:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:739:8 CtxImplC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:744:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:749:12 conv");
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
        out
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:773:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:786:8 CtxBoxC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:791:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:796:12 conv");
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
        self.f = out;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:820:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:829:8 ctx_elem_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:834:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:839:8 conv");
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
    [out]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:862:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:870:8 ctx_out_c");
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
    *ctx_o = out;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:903:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    out
}

pub fn flow_try_ok_call() {
    let _a = p("fixture.rs:48:8 flow_try_ok_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_ok_generic() {
    let _a = p("fixture.rs:55:8 flow_try_ok_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:62:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:68:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:73:8 conv");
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

pub fn flow_try_ok_file() {
    let _a = p("fixture.rs:96:8 flow_try_ok_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_ok_pkg() {
    let _a = p("fixture.rs:103:8 flow_try_ok_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_ok_closure() {
    let _a = p("fixture.rs:110:8 flow_try_ok_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:113:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:118:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:123:12 conv");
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
        let _a = p("fixture.rs:156:8 CtxImplE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:161:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:166:12 conv");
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
    let _a = p("fixture.rs:190:8 flow_try_ok_iface");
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
        let _a = p("fixture.rs:203:8 CtxBoxE::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:208:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:213:12 conv");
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
    let _a = p("fixture.rs:237:8 flow_try_ok_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:246:8 ctx_elem_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:251:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:256:8 conv");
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
    let _a = p("fixture.rs:279:8 flow_try_ok_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:287:8 ctx_out_e");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:292:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:297:8 conv");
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
    let _a = p("fixture.rs:320:8 flow_try_ok_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:329:8 ctx_call_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:334:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:339:8 conv");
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
    let _a = p("fixture.rs:362:8 flow_try_early_return_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_early_return_generic() {
    let _a = p("fixture.rs:369:8 flow_try_early_return_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:376:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:382:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:387:8 conv");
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

pub fn flow_try_early_return_file() {
    let _a = p("fixture.rs:410:8 flow_try_early_return_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_early_return_pkg() {
    let _a = p("fixture.rs:417:8 flow_try_early_return_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_early_return_closure() {
    let _a = p("fixture.rs:424:8 flow_try_early_return_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:427:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:432:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:437:12 conv");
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
        let _a = p("fixture.rs:470:8 CtxImplI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:475:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:480:12 conv");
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
    let _a = p("fixture.rs:504:8 flow_try_early_return_iface");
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
        let _a = p("fixture.rs:517:8 CtxBoxI::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:522:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:527:12 conv");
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
    let _a = p("fixture.rs:551:8 flow_try_early_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:560:8 ctx_elem_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:565:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:570:8 conv");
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
    let _a = p("fixture.rs:593:8 flow_try_early_return_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:601:8 ctx_out_i");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:606:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:611:8 conv");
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
    let _a = p("fixture.rs:634:8 flow_try_early_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:643:8 ctx_call_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:648:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:653:8 conv");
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
    let _a = p("fixture.rs:676:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:683:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:690:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:696:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:701:8 conv");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:724:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:731:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:738:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:741:18 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:746:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:751:12 conv");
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
        let _a = p("fixture.rs:784:8 CtxImplC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:789:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:794:12 conv");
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
    let _a = p("fixture.rs:818:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:831:8 CtxBoxC::run");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:836:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:841:12 conv");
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
    let _a = p("fixture.rs:865:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:874:8 ctx_elem_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:879:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:884:8 conv");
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
    let _a = p("fixture.rs:907:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:915:8 ctx_out_c");
    struct FlErr<T>(T);
    
    impl<T> From<T> for FlErr<T> {
        fn from(e: T) -> FlErr<T> {
            let _a = p("fixture.rs:920:12 from");
            FlErr(e)
        }
    }
    fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
        let _a = p("fixture.rs:925:8 conv");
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
    let _a = p("fixture.rs:948:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

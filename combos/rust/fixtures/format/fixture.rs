use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:18:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:26:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:35:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_call() {
    let _a = p("fixture.rs:50:8 flow_display_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_display_generic() {
    let _a = p("fixture.rs:56:8 flow_display_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:62:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:66:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:74:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:83:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_file() {
    let _a = p("fixture.rs:98:8 flow_display_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_display_pkg() {
    let _a = p("fixture.rs:104:8 flow_display_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_display_closure() {
    let _a = p("fixture.rs:110:8 flow_display_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:113:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:116:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:124:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:133:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: 20 };
        let z = P { v: 30 };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:157:8 CtxImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:160:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:168:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:177:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: 20 };
        let z = P { v: 30 };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn flow_display_iface() {
    let _a = p("fixture.rs:193:8 flow_display_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_display_field() {
    let _a = p("fixture.rs:204:8 flow_display_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:211:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:219:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:228:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_elem() {
    let _a = p("fixture.rs:243:8 flow_display_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:249:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:257:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:266:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:281:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_display_ref() {
    let _a = p("fixture.rs:286:8 flow_display_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:293:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:301:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:310:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:325:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:328:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:336:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:345:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:360:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:366:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:372:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:376:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:384:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:393:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:408:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:414:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:420:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:423:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:426:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:434:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:443:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let y = P { v: 20 };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:467:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:470:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:478:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:487:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let y = P { v: 20 };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:503:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:514:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:521:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:529:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:538:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:553:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:559:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:567:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:576:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:591:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:596:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:603:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:611:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:620:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

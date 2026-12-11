use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:635:8 ctx_call_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:638:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:646:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:655:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_string_call() {
    let _a = p("fixture.rs:670:8 flow_display_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_display_string_generic() {
    let _a = p("fixture.rs:676:8 flow_display_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:682:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:686:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:694:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:703:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_string_file() {
    let _a = p("fixture.rs:718:8 flow_display_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_display_string_pkg() {
    let _a = p("fixture.rs:724:8 flow_display_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_display_string_closure() {
    let _a = p("fixture.rs:730:8 flow_display_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:733:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:736:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:744:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:753:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:777:8 CtxImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:780:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:788:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:797:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn flow_display_string_iface() {
    let _a = p("fixture.rs:813:8 flow_display_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_display_string_field() {
    let _a = p("fixture.rs:824:8 flow_display_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:831:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:839:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:848:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_string_elem() {
    let _a = p("fixture.rs:863:8 flow_display_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:869:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:877:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:886:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:901:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_display_string_ref() {
    let _a = p("fixture.rs:906:8 flow_display_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:913:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:921:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:930:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:945:8 ctx_call_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:948:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:956:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:965:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:980:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:986:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:992:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:996:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1004:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1013:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1028:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1034:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1040:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1043:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1046:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1054:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1063:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1087:8 CtxImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1090:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1098:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1107:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1123:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1134:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1141:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1149:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1158:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1173:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1179:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1187:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1196:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1211:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1216:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1223:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1231:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1240:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_display_bound() {
    let _a = p("fixture.rs:1255:8 flow_display_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1261:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1273:8 CtxBoundImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1276:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1284:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1293:16 fmt");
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

pub fn flow_display_impl_arg() {
    let _a = p("fixture.rs:1309:8 flow_display_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1315:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1327:8 CtxImplArgImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1330:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1338:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1347:16 fmt");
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

pub fn flow_display_impl_ret() {
    let _a = p("fixture.rs:1363:8 flow_display_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1370:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1382:8 CtxMakeImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1385:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1393:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1402:16 fmt");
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

pub fn flow_display_bound_dyn() {
    let _a = p("fixture.rs:1418:8 flow_display_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1424:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1436:8 CtxDynImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1439:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1447:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1456:16 fmt");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1472:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1478:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1490:8 CtxBoundImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1493:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1501:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1510:16 fmt");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1526:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1532:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1544:8 CtxImplArgImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1547:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1555:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1564:16 fmt");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1580:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1587:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1599:8 CtxMakeImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1602:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1610:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1619:16 fmt");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1635:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1641:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1653:8 CtxDynImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1656:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1664:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1673:16 fmt");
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

pub fn flow_display_string_bound() {
    let _a = p("fixture.rs:1689:8 flow_display_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1695:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1707:8 CtxBoundImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1710:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1718:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1727:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn flow_display_string_impl_arg() {
    let _a = p("fixture.rs:1743:8 flow_display_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1749:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1761:8 CtxImplArgImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1764:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1772:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1781:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn flow_display_string_impl_ret() {
    let _a = p("fixture.rs:1797:8 flow_display_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1804:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1816:8 CtxMakeImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1819:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1827:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1836:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn flow_display_string_bound_dyn() {
    let _a = p("fixture.rs:1852:8 flow_display_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1858:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1870:8 CtxDynImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1873:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1881:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1890:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1906:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1912:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1924:8 CtxBoundImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1927:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1935:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1944:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1960:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1966:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1978:8 CtxImplArgImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1981:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1989:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1998:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2014:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2021:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2033:8 CtxMakeImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:2036:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2044:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2053:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2069:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2075:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2087:8 CtxDynImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:2090:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2098:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2107:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let s = format!("{}", x);
        let t = format!("{:?}", y);
    }
}

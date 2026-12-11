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
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_call() {
    let _a = p("fixture.rs:48:8 flow_display_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_display_generic() {
    let _a = p("fixture.rs:54:8 flow_display_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:60:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:64:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:72:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:81:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_file() {
    let _a = p("fixture.rs:94:8 flow_display_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_display_pkg() {
    let _a = p("fixture.rs:100:8 flow_display_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_display_closure() {
    let _a = p("fixture.rs:106:8 flow_display_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:109:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:112:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:120:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:129:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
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
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:154:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:162:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:171:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_iface() {
    let _a = p("fixture.rs:185:8 flow_display_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_display_field() {
    let _a = p("fixture.rs:196:8 flow_display_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:203:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:211:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:220:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_elem() {
    let _a = p("fixture.rs:233:8 flow_display_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:239:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:247:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:256:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:269:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_display_ref() {
    let _a = p("fixture.rs:274:8 flow_display_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:281:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:289:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:298:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:311:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:314:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:322:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:331:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:344:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:350:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:356:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:360:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:368:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:377:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:390:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:396:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:402:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:405:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:408:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:416:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:425:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:447:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:450:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:458:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:467:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:481:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:492:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:499:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:507:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:516:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:529:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:535:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:543:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:552:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:565:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:570:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:577:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:585:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:594:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:607:8 ctx_call_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:610:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:618:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:627:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: "c20".to_string() };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_string_call() {
    let _a = p("fixture.rs:640:8 flow_display_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_display_string_generic() {
    let _a = p("fixture.rs:646:8 flow_display_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:652:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:656:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:664:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:673:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: "c20".to_string() };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_string_file() {
    let _a = p("fixture.rs:686:8 flow_display_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_display_string_pkg() {
    let _a = p("fixture.rs:692:8 flow_display_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_display_string_closure() {
    let _a = p("fixture.rs:698:8 flow_display_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:701:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:704:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:712:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:721:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:743:8 CtxImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:746:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:754:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:763:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_string_iface() {
    let _a = p("fixture.rs:777:8 flow_display_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_display_string_field() {
    let _a = p("fixture.rs:788:8 flow_display_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:795:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:803:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:812:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: "c20".to_string() };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_string_elem() {
    let _a = p("fixture.rs:825:8 flow_display_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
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
    let z = P { v: "c20".to_string() };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:861:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_display_string_ref() {
    let _a = p("fixture.rs:866:8 flow_display_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:873:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:881:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:890:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: "c20".to_string() };
    assert!(d(), "{} failed", x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:903:8 ctx_call_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:906:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:914:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:923:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:936:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:942:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:948:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:952:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:960:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:969:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:982:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:988:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:994:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:997:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1000:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1008:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1017:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1039:8 CtxImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1042:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1050:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1059:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1073:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1084:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1091:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1099:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1108:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1121:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1127:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1135:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1144:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1157:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1162:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1169:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1177:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1186:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_bound() {
    let _a = p("fixture.rs:1199:8 flow_display_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1205:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1217:8 CtxBoundImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1220:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1228:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1237:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_impl_arg() {
    let _a = p("fixture.rs:1251:8 flow_display_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1257:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1269:8 CtxImplArgImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1272:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1280:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1289:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_impl_ret() {
    let _a = p("fixture.rs:1303:8 flow_display_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1310:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1322:8 CtxMakeImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1325:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1333:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1342:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_bound_dyn() {
    let _a = p("fixture.rs:1356:8 flow_display_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1362:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1374:8 CtxDynImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1377:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1385:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1394:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1408:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1414:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1426:8 CtxBoundImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1429:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1437:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1446:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1460:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1466:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1478:8 CtxImplArgImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1481:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1489:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1498:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1512:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1519:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1531:8 CtxMakeImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1534:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1542:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1551:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1565:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1571:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1583:8 CtxDynImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1586:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1594:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1603:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_string_bound() {
    let _a = p("fixture.rs:1617:8 flow_display_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1623:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1635:8 CtxBoundImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1638:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1646:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1655:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_string_impl_arg() {
    let _a = p("fixture.rs:1669:8 flow_display_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1675:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1687:8 CtxImplArgImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1690:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1698:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1707:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_string_impl_ret() {
    let _a = p("fixture.rs:1721:8 flow_display_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1728:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1740:8 CtxMakeImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1743:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1751:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1760:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_string_bound_dyn() {
    let _a = p("fixture.rs:1774:8 flow_display_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1780:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1792:8 CtxDynImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1795:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1803:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1812:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: "c20".to_string() };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1826:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1832:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1844:8 CtxBoundImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1847:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1855:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1864:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1878:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1884:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1896:8 CtxImplArgImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1899:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1907:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1916:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1930:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1937:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1949:8 CtxMakeImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1952:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1960:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1969:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1983:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1989:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2001:8 CtxDynImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:2004:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2012:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:2021:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: "c10".to_string() };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

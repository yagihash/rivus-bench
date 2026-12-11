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
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:27:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_call() {
    let _a = p("fixture.rs:44:8 flow_dbg_return_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dbg_return_generic() {
    let _a = p("fixture.rs:50:8 flow_dbg_return_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:60:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:69:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_file() {
    let _a = p("fixture.rs:86:8 flow_dbg_return_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_dbg_return_pkg() {
    let _a = p("fixture.rs:92:8 flow_dbg_return_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_dbg_return_closure() {
    let _a = p("fixture.rs:98:8 flow_dbg_return_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:104:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:113:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:139:8 CtxImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:142:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:151:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_iface() {
    let _a = p("fixture.rs:169:8 flow_dbg_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dbg_return_field() {
    let _a = p("fixture.rs:180:8 flow_dbg_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:187:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:196:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_elem() {
    let _a = p("fixture.rs:213:8 flow_dbg_return_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:219:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:228:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:245:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dbg_return_ref() {
    let _a = p("fixture.rs:250:8 flow_dbg_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:257:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:266:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:283:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:286:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:295:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:312:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:318:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:328:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:337:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:354:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:360:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:366:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:369:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:372:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:381:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:410:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:419:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:437:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:455:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:464:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:487:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:496:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:525:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:534:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:551:8 ctx_call_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:554:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:563:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_string_call() {
    let _a = p("fixture.rs:580:8 flow_dbg_return_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_dbg_return_string_generic() {
    let _a = p("fixture.rs:586:8 flow_dbg_return_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:592:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:596:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:605:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_string_file() {
    let _a = p("fixture.rs:622:8 flow_dbg_return_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_dbg_return_string_pkg() {
    let _a = p("fixture.rs:628:8 flow_dbg_return_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_dbg_return_string_closure() {
    let _a = p("fixture.rs:634:8 flow_dbg_return_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:637:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:640:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:649:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:675:8 CtxImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:678:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:687:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_string_iface() {
    let _a = p("fixture.rs:705:8 flow_dbg_return_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_dbg_return_string_field() {
    let _a = p("fixture.rs:716:8 flow_dbg_return_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:723:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:732:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_string_elem() {
    let _a = p("fixture.rs:749:8 flow_dbg_return_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:755:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:764:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:781:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_dbg_return_string_ref() {
    let _a = p("fixture.rs:786:8 flow_dbg_return_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:793:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:802:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:819:8 ctx_call_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:822:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:831:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:848:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:854:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:860:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:864:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:873:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:890:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:896:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:902:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:905:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:908:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:917:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:943:8 CtxImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:946:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:955:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:973:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:984:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:991:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1000:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1017:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1023:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1032:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1049:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1054:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1061:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1070:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_bound() {
    let _a = p("fixture.rs:1087:8 flow_dbg_return_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1093:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1105:8 CtxBoundImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1108:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1117:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_impl_arg() {
    let _a = p("fixture.rs:1135:8 flow_dbg_return_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1141:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1153:8 CtxImplArgImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1156:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1165:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_impl_ret() {
    let _a = p("fixture.rs:1183:8 flow_dbg_return_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1190:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1202:8 CtxMakeImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1205:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1214:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_bound_dyn() {
    let _a = p("fixture.rs:1232:8 flow_dbg_return_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1238:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1250:8 CtxDynImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1253:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1262:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1280:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1286:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1298:8 CtxBoundImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1301:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1310:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1328:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1334:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1346:8 CtxImplArgImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1349:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1358:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1376:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1383:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1395:8 CtxMakeImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1398:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1407:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1425:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1431:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1443:8 CtxDynImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:1446:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1455:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_string_bound() {
    let _a = p("fixture.rs:1473:8 flow_dbg_return_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1479:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1491:8 CtxBoundImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1494:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1503:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_string_impl_arg() {
    let _a = p("fixture.rs:1521:8 flow_dbg_return_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1527:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1539:8 CtxImplArgImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1542:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1551:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_string_impl_ret() {
    let _a = p("fixture.rs:1569:8 flow_dbg_return_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1576:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1588:8 CtxMakeImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1591:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1600:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_string_bound_dyn() {
    let _a = p("fixture.rs:1618:8 flow_dbg_return_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1624:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1636:8 CtxDynImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1639:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1648:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1666:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1672:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1684:8 CtxBoundImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1687:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1696:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1714:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1720:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1732:8 CtxImplArgImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1735:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1744:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1762:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1769:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1781:8 CtxMakeImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1784:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1793:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1811:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1817:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1829:8 CtxDynImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1832:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1841:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

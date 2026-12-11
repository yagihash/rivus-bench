use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:19:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_call() {
    let _a = p("fixture.rs:35:8 flow_field_first_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_field_first_generic() {
    let _a = p("fixture.rs:41:8 flow_field_first_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:52:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_file() {
    let _a = p("fixture.rs:68:8 flow_field_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_field_first_pkg() {
    let _a = p("fixture.rs:74:8 flow_field_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_field_first_closure() {
    let _a = p("fixture.rs:80:8 flow_field_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:83:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:87:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:112:8 CtxImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:116:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_iface() {
    let _a = p("fixture.rs:133:8 flow_field_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_field_first_field() {
    let _a = p("fixture.rs:144:8 flow_field_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:152:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_elem() {
    let _a = p("fixture.rs:168:8 flow_field_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:175:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:191:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_field_first_ref() {
    let _a = p("fixture.rs:196:8 flow_field_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:204:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:220:8 ctx_call_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:224:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:240:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:246:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:252:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:257:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:273:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:279:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:292:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:317:8 CtxImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:321:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:338:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:349:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:357:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:373:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:380:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:396:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:401:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:409:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:425:8 ctx_call_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:429:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_call() {
    let _a = p("fixture.rs:445:8 flow_field_first_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_field_first_string_generic() {
    let _a = p("fixture.rs:451:8 flow_field_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:457:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:462:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_file() {
    let _a = p("fixture.rs:478:8 flow_field_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_field_first_string_pkg() {
    let _a = p("fixture.rs:484:8 flow_field_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_field_first_string_closure() {
    let _a = p("fixture.rs:490:8 flow_field_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:493:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:497:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:522:8 CtxImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:526:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_iface() {
    let _a = p("fixture.rs:543:8 flow_field_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_field_first_string_field() {
    let _a = p("fixture.rs:554:8 flow_field_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:562:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_elem() {
    let _a = p("fixture.rs:578:8 flow_field_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:585:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:601:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_field_first_string_ref() {
    let _a = p("fixture.rs:606:8 flow_field_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:614:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:630:8 ctx_call_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:634:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:650:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:656:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:662:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:667:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:683:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:689:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:695:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:698:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:702:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:727:8 CtxImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:731:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:748:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:759:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:767:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:783:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:790:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:806:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:811:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:819:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_bound() {
    let _a = p("fixture.rs:835:8 flow_field_first_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:841:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:853:8 CtxBoundImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:857:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_impl_arg() {
    let _a = p("fixture.rs:874:8 flow_field_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:880:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:892:8 CtxImplArgImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:896:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_impl_ret() {
    let _a = p("fixture.rs:913:8 flow_field_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:920:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:932:8 CtxMakeImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:936:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_bound_dyn() {
    let _a = p("fixture.rs:953:8 flow_field_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:959:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:971:8 CtxDynImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:975:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:992:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:998:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1010:8 CtxBoundImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1014:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1031:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1037:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1049:8 CtxImplArgImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1053:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1070:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1077:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1089:8 CtxMakeImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1093:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1110:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1116:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1128:8 CtxDynImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1132:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_bound() {
    let _a = p("fixture.rs:1149:8 flow_field_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_si(&CtxBoundImplSI, ctx_s);
}

fn ctx_bound_si<CtxT: CtxBoundSI>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1155:4 ctx_bound_si");
    ctx_r.run(ctx_p);
}

trait CtxBoundSI {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSI;

impl CtxBoundSI for CtxBoundImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1167:8 CtxBoundImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1171:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_impl_arg() {
    let _a = p("fixture.rs:1188:8 flow_field_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_si(&CtxImplArgImplSI, ctx_s);
}

fn ctx_implarg_si(ctx_r: &impl CtxImplArgSI, ctx_p: String) {
    let _a = p("fixture.rs:1194:4 ctx_implarg_si");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSI;

impl CtxImplArgSI for CtxImplArgImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1206:8 CtxImplArgImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1210:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_impl_ret() {
    let _a = p("fixture.rs:1227:8 flow_field_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_si();
    ctx_r.run(ctx_s);
}

fn ctx_make_si() -> impl CtxMakeSI {
    let _a = p("fixture.rs:1234:4 ctx_make_si");
    CtxMakeImplSI
}

trait CtxMakeSI {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSI;

impl CtxMakeSI for CtxMakeImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1246:8 CtxMakeImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1250:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_bound_dyn() {
    let _a = p("fixture.rs:1267:8 flow_field_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_si(&CtxDynImplSI, ctx_s);
}

fn ctx_dynarg_si(ctx_r: &dyn CtxDynSI, ctx_p: String) {
    let _a = p("fixture.rs:1273:4 ctx_dynarg_si");
    ctx_r.run(ctx_p);
}

trait CtxDynSI {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSI;

impl CtxDynSI for CtxDynImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1285:8 CtxDynImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1289:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1306:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1312:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1324:8 CtxBoundImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1328:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1345:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1351:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1363:8 CtxImplArgImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1367:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1384:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1391:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1403:8 CtxMakeImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1407:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1424:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1430:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1442:8 CtxDynImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1446:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
    }
}

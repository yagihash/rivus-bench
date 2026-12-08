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
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_call() {
    let _a = p("fixture.rs:32:8 flow_field_first_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_field_first_generic() {
    let _a = p("fixture.rs:38:8 flow_field_first_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:49:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_file() {
    let _a = p("fixture.rs:62:8 flow_field_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_field_first_pkg() {
    let _a = p("fixture.rs:68:8 flow_field_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_field_first_closure() {
    let _a = p("fixture.rs:74:8 flow_field_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:77:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:81:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: i64 = 30;
        let x = FlD { v: 10 };
        let y = FlD { v: ctx_src };
        let pair = FlPair(y, x);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:103:8 CtxImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:107:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: i64 = 30;
        let x = FlD { v: 10 };
        let y = FlD { v: ctx_src };
        let pair = FlPair(y, x);
    }
}

pub fn flow_field_first_iface() {
    let _a = p("fixture.rs:121:8 flow_field_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_field_first_field() {
    let _a = p("fixture.rs:132:8 flow_field_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:140:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_elem() {
    let _a = p("fixture.rs:153:8 flow_field_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:160:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:173:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_field_first_ref() {
    let _a = p("fixture.rs:178:8 flow_field_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:186:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_call_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:203:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:216:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:222:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:228:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:233:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:246:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:252:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:258:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:265:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let pair = FlPair(y, x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:287:8 CtxImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:291:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let pair = FlPair(y, x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:305:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:316:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:324:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:337:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:344:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:357:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:362:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:370:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:383:8 ctx_call_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:387:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_call() {
    let _a = p("fixture.rs:400:8 flow_field_first_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_field_first_string_generic() {
    let _a = p("fixture.rs:406:8 flow_field_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:417:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_file() {
    let _a = p("fixture.rs:430:8 flow_field_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_field_first_string_pkg() {
    let _a = p("fixture.rs:436:8 flow_field_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_field_first_string_closure() {
    let _a = p("fixture.rs:442:8 flow_field_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:445:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:449:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: String = "c30".to_string();
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair(y, x);
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:471:8 CtxImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:475:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: String = "c30".to_string();
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair(y, x);
    }
}

pub fn flow_field_first_string_iface() {
    let _a = p("fixture.rs:489:8 flow_field_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_field_first_string_field() {
    let _a = p("fixture.rs:500:8 flow_field_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:508:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_elem() {
    let _a = p("fixture.rs:521:8 flow_field_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:528:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:541:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_field_first_string_ref() {
    let _a = p("fixture.rs:546:8 flow_field_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:554:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:567:8 ctx_call_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:571:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:584:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:590:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:596:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:601:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:614:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:620:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:626:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:629:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:633:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let pair = FlPair(y, x);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:655:8 CtxImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:659:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair(FlD, FlD);
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let pair = FlPair(y, x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:673:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:684:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:692:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:705:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:712:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:725:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:730:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:738:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

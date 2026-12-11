use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:19:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_call() {
    let _a = p("fixture.rs:39:8 flow_payload_first_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_payload_first_generic() {
    let _a = p("fixture.rs:45:8 flow_payload_first_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:51:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:56:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_file() {
    let _a = p("fixture.rs:76:8 flow_payload_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_payload_first_pkg() {
    let _a = p("fixture.rs:82:8 flow_payload_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_payload_first_closure() {
    let _a = p("fixture.rs:88:8 flow_payload_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:91:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:95:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:124:8 CtxImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:128:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_iface() {
    let _a = p("fixture.rs:149:8 flow_payload_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_payload_first_field() {
    let _a = p("fixture.rs:160:8 flow_payload_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:168:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_elem() {
    let _a = p("fixture.rs:188:8 flow_payload_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:195:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:215:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_payload_first_ref() {
    let _a = p("fixture.rs:220:8 flow_payload_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:228:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:248:8 ctx_call_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:252:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:272:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:278:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:284:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:289:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:309:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:315:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:321:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:324:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:328:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:357:8 CtxImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:361:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:382:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:393:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:401:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:421:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:428:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:448:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:453:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:461:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:481:8 ctx_call_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:485:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = "c30".to_string();
    let x = FlD { v: ctx_src };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_string_call() {
    let _a = p("fixture.rs:505:8 flow_payload_first_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_payload_first_string_generic() {
    let _a = p("fixture.rs:511:8 flow_payload_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:517:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:522:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = "c30".to_string();
    let x = FlD { v: ctx_src };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_string_file() {
    let _a = p("fixture.rs:542:8 flow_payload_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_payload_first_string_pkg() {
    let _a = p("fixture.rs:548:8 flow_payload_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_payload_first_string_closure() {
    let _a = p("fixture.rs:554:8 flow_payload_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:557:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:561:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:590:8 CtxImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:594:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_iface() {
    let _a = p("fixture.rs:615:8 flow_payload_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_payload_first_string_field() {
    let _a = p("fixture.rs:626:8 flow_payload_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:634:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = "c30".to_string();
    let x = FlD { v: ctx_src };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_string_elem() {
    let _a = p("fixture.rs:654:8 flow_payload_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:661:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = "c30".to_string();
    let x = FlD { v: ctx_src };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:681:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_payload_first_string_ref() {
    let _a = p("fixture.rs:686:8 flow_payload_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:694:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = "c30".to_string();
    let x = FlD { v: ctx_src };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:714:8 ctx_call_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:718:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:738:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:744:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:750:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:755:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:775:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:781:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:787:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:790:18 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:794:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:823:8 CtxImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:827:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:848:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:859:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:867:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:887:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:894:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:914:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:919:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:927:12 drop");
            sink_string(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_first_bound() {
    let _a = p("fixture.rs:947:8 flow_payload_first_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:953:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:965:8 CtxBoundImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:969:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_impl_arg() {
    let _a = p("fixture.rs:990:8 flow_payload_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:996:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1008:8 CtxImplArgImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1012:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_impl_ret() {
    let _a = p("fixture.rs:1033:8 flow_payload_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1040:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1052:8 CtxMakeImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1056:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_bound_dyn() {
    let _a = p("fixture.rs:1077:8 flow_payload_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1083:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1095:8 CtxDynImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1099:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1120:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1126:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1138:8 CtxBoundImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1142:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1163:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1169:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1181:8 CtxImplArgImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1185:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1206:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1213:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1225:8 CtxMakeImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1229:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1250:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1256:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1268:8 CtxDynImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1272:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_bound() {
    let _a = p("fixture.rs:1293:8 flow_payload_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_si(&CtxBoundImplSI, ctx_s);
}

fn ctx_bound_si<CtxT: CtxBoundSI>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1299:4 ctx_bound_si");
    ctx_r.run(ctx_p);
}

trait CtxBoundSI {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSI;

impl CtxBoundSI for CtxBoundImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1311:8 CtxBoundImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1315:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_impl_arg() {
    let _a = p("fixture.rs:1336:8 flow_payload_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_si(&CtxImplArgImplSI, ctx_s);
}

fn ctx_implarg_si(ctx_r: &impl CtxImplArgSI, ctx_p: String) {
    let _a = p("fixture.rs:1342:4 ctx_implarg_si");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSI;

impl CtxImplArgSI for CtxImplArgImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1354:8 CtxImplArgImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1358:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_impl_ret() {
    let _a = p("fixture.rs:1379:8 flow_payload_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_si();
    ctx_r.run(ctx_s);
}

fn ctx_make_si() -> impl CtxMakeSI {
    let _a = p("fixture.rs:1386:4 ctx_make_si");
    CtxMakeImplSI
}

trait CtxMakeSI {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSI;

impl CtxMakeSI for CtxMakeImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1398:8 CtxMakeImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1402:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_bound_dyn() {
    let _a = p("fixture.rs:1423:8 flow_payload_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_si(&CtxDynImplSI, ctx_s);
}

fn ctx_dynarg_si(ctx_r: &dyn CtxDynSI, ctx_p: String) {
    let _a = p("fixture.rs:1429:4 ctx_dynarg_si");
    ctx_r.run(ctx_p);
}

trait CtxDynSI {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSI;

impl CtxDynSI for CtxDynImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1441:8 CtxDynImplSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1445:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1466:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1472:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1484:8 CtxBoundImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1488:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1509:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1515:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1527:8 CtxImplArgImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1531:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1552:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1559:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1571:8 CtxMakeImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1575:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1596:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1602:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1614:8 CtxDynImplSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1618:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

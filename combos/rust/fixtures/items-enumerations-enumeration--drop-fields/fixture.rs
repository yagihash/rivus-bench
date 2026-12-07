use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:16:12 drop");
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
    let _a = p("fixture.rs:36:8 flow_payload_first_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_payload_first_generic() {
    let _a = p("fixture.rs:42:8 flow_payload_first_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:53:12 drop");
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

pub fn flow_payload_first_closure() {
    let _a = p("fixture.rs:73:8 flow_payload_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:76:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:80:16 drop");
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
        let _a = p("fixture.rs:109:8 CtxImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:113:16 drop");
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
    let _a = p("fixture.rs:134:8 flow_payload_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_payload_first_field() {
    let _a = p("fixture.rs:145:8 flow_payload_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:153:12 drop");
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
    let _a = p("fixture.rs:173:8 flow_payload_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:180:12 drop");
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
    let _a = p("fixture.rs:200:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_payload_first_ref() {
    let _a = p("fixture.rs:205:8 flow_payload_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:213:12 drop");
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
    let _a = p("fixture.rs:233:8 ctx_call_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:237:12 drop");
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
    let _a = p("fixture.rs:257:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:263:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:269:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:274:12 drop");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:294:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:301:16 drop");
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
        let _a = p("fixture.rs:330:8 CtxImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:334:16 drop");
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
    let _a = p("fixture.rs:355:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:366:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:374:12 drop");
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
    let _a = p("fixture.rs:394:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:421:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:426:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:434:12 drop");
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

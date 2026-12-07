use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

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

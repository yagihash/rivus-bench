use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:16:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn flow_elem_first_call() {
    let _a = p("fixture.rs:28:8 flow_elem_first_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_elem_first_generic() {
    let _a = p("fixture.rs:34:8 flow_elem_first_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:45:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn flow_elem_first_closure() {
    let _a = p("fixture.rs:57:8 flow_elem_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:60:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:64:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let arr = [x, y];
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:85:8 CtxImplI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:89:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let arr = [x, y];
    }
}

pub fn flow_elem_first_iface() {
    let _a = p("fixture.rs:102:8 flow_elem_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_elem_first_field() {
    let _a = p("fixture.rs:113:8 flow_elem_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:121:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn flow_elem_first_elem() {
    let _a = p("fixture.rs:133:8 flow_elem_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:140:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:152:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_elem_first_ref() {
    let _a = p("fixture.rs:157:8 flow_elem_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:165:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:177:8 ctx_call_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:181:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:193:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:199:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:205:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:210:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:229:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let arr = [x, y];
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:250:8 CtxImplC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:254:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let arr = [x, y];
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:267:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:278:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:286:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:298:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:305:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:317:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:322:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:330:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let arr = [x, y];
}
